package chaos

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	authentikv1alpha1 "github.com/JeffResc/authentik-k8s-operator/api/v1alpha1"
	"github.com/JeffResc/authentik-k8s-operator/internal/authentik"
	"github.com/JeffResc/authentik-k8s-operator/internal/webhook"
)

// Each test in this file covers a defect that chaos testing found.

// An application without bindings is open to every Authentik user. If the
// operator replaces a binding, a failure must not leave the application open.
func TestBindingReplacement_NeverOpensApplication(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.create(newOAuth2App("web", "staff"))
		time.Sleep(settleTime)

		e.authentik.inject(&fault{
			match: requestTo(http.MethodPost, "policies/bindings"),
			apply: respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		})
		e.updateOAuth2App("web", func(app *authentikv1alpha1.AuthentikOAuth2Application) {
			app.Spec.GroupBindings = []string{"admins"}
		})
		return applicationOpenDuring(e, "web", time.Hour)
	}))
}

// A misspelled group name must not publish the application to everyone.
func TestUnknownGroup_NeverOpensApplication(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.create(newOAuth2App("web", "no-such-group"))
		return applicationOpenDuring(e, "web", time.Hour)
	}))
}

// Authentik deletes the bindings of a group together with the group. The
// operator must keep a group that an application still uses.
func TestGroupDeletion_NeverOpensApplication(t *testing.T) {
	for _, app := range []client.Object{newOAuth2App("web", "team"), newSAMLApp("web", "team")} {
		t.Run(fmt.Sprintf("%T", app), func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				op := e.startOperator()
				defer op.stop()
				group := newGroup("team")
				e.create(group, app)
				time.Sleep(settleTime)
				if d := e.divergence(); len(d) > 0 {
					return d
				}

				e.delete(group)
				if open := applicationOpenDuring(e, "web", time.Hour); open != nil {
					return open
				}

				e.delete(app)
				time.Sleep(settleTime)
				return e.divergence()
			}))
		})
	}
}

// If the last bound group disappears from Authentik, the operator must close the
// application, and open it to the group again when the group is back.
func TestGroupLostInAuthentik_ClosesApplication(t *testing.T) {
	for _, app := range []client.Object{newOAuth2App("web", "staff"), newSAMLApp("web", "staff")} {
		t.Run(fmt.Sprintf("%T", app), func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				op := e.startOperator()
				defer op.stop()
				e.create(app)
				time.Sleep(settleTime)

				e.authentik.deleteGroup("staff")
				time.Sleep(settleTime)
				if open := applicationOpenDuring(e, "web", time.Hour); open != nil {
					return open
				}

				e.authentik.addGroup("staff")
				time.Sleep(settleTime)
				return e.divergence()
			}))
		})
	}
}

// An application that is still bound to another group must keep its provider.
func TestOneOfTwoGroupsLostInAuthentik_KeepsProvider(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.create(newOAuth2App("web", "staff", "admins"))
		time.Sleep(settleTime)

		e.authentik.deleteGroup("staff")
		time.Sleep(settleTime)
		if app := e.authentik.find(&e.authentik.apps, "slug", "web"); len(app) != 1 || app[0]["provider"] == nil {
			return []string{"application lost its provider"}
		}
		return nil
	}))
}

// applicationOpenDuring samples Authentik every second and reports for how
// long the application had a provider but no binding.
func applicationOpenDuring(e *env, slug string, d time.Duration) []string {
	open := time.Duration(0)
	for elapsed := time.Duration(0); elapsed < d; elapsed += time.Second {
		time.Sleep(time.Second)
		app := e.authentik.find(&e.authentik.apps, "slug", slug)
		if len(app) == 1 && app[0]["provider"] != nil && len(e.authentik.boundGroups(slug)) == 0 {
			open += time.Second
		}
	}
	if open == 0 {
		return nil
	}
	return []string{fmt.Sprintf("application was open to every user for %v of %v", open, d)}
}

// A resource that never synced has no provider ID or group UID in its status.
// Deleting it must still remove what the operator created.
func TestDeleteBeforeFirstSync_LeavesNoOrphans(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		// The provider is created, then the unknown group blocks the sync.
		e.create(newOAuth2App("web", "no-such-group"), newSAMLApp("legacy", "no-such-group"))
		time.Sleep(settleTime)
		e.delete(newOAuth2App("web"), newSAMLApp("legacy"))
		time.Sleep(settleTime)
		return e.divergence()
	}))
}

// The same defect for groups needs a crash between the create and the status update.
func TestCrashDuringCreateThenDelete_LeavesNoOrphans(t *testing.T) {
	for kind, newObject := range kinds {
		t.Run(kind, func(t *testing.T) {
			requireNone(t, sweepCrashPoints(t, func(e *env, n int) ([]string, bool) {
				crashed := crashAt(e, n, func() { e.create(newObject()) })
				e.delete(newObject())
				op := e.startOperator()
				defer op.stop()
				time.Sleep(crashWindow)
				return e.divergence(), crashed
			}))
		})
	}
}

// If two operators create the same object and one crashes before it can remove
// its duplicate, the deletion of the resource must remove the duplicate.
func TestDeleteWithLeftoverDuplicates_LeavesNoOrphans(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		web, legacy := newOAuth2App("web"), newSAMLApp("legacy")
		e.create(web, legacy)
		time.Sleep(settleTime)

		c, err := authentik.NewClient(authentikURL, "token")
		if err != nil {
			e.t.Fatal(err)
		}
		ctx := context.Background()
		_, err1 := c.CreateOAuth2Provider(ctx, "creating_uid-web", &authentik.OAuth2ProviderOptions{
			AuthorizationFlow: "authorize", InvalidationFlow: "invalidate",
			RedirectURIs: web.Spec.Provider.RedirectURIs, Scopes: []string{"openid"},
		})
		_, err2 := c.CreateSAMLProvider(ctx, "creating_uid-legacy", &authentik.SAMLProviderOptions{
			AuthorizationFlow: "authorize", InvalidationFlow: "invalidate", ACSUrl: legacy.Spec.Provider.ACSUrl,
		})
		_, err3 := c.CreateApplication(ctx, "creating_uid-web", "web", 0, nil)
		_, err4 := c.CreateApplication(ctx, "creating_uid-legacy", "legacy", 0, nil)
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			e.t.Fatal(err)
		}

		e.delete(newOAuth2App("web"), newSAMLApp("legacy"))
		time.Sleep(settleTime)
		return e.divergence()
	}))
}

// Some ingress controllers answer 404 while a backend is down. That is not
// proof that an object does not exist.
func TestDeleteDuringIngress404_LeavesNoOrphans(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		createOneOfEach(e)
		time.Sleep(settleTime)
		remove := e.authentik.inject(&fault{
			match: anyRequest, apply: respond(http.StatusNotFound, "text/plain", "404 page not found"),
		})
		e.delete(newOAuth2App("web"), newSAMLApp("legacy"), newGroup("team"))
		time.Sleep(time.Minute)
		remove()
		time.Sleep(settleTime)
		return e.divergence()
	}))
}

// Two requests that never get an answer must not stop reconciliation of all
// other applications.
func TestHungRequests_DoNotBlockOtherResources(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.authentik.inject(&fault{match: anyRequest, apply: hang, limit: 2})
		e.create(newOAuth2App("hung-1"), newOAuth2App("hung-2"))
		time.Sleep(time.Minute)
		e.create(newOAuth2App("healthy"))
		time.Sleep(24 * time.Hour)
		return e.divergence()
	}))
}

// The server chooses the Retry-After value. The operator must limit it.
func TestLongRetryAfter_IsCapped(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.authentik.inject(&fault{match: anyRequest, limit: 2, apply: func(*http.Request, func() *http.Response) (*http.Response, error) {
			resp := response(http.StatusServiceUnavailable, "text/html", "maintenance")
			resp.Header.Set("Retry-After", "86400")
			return resp, nil
		}})
		e.create(newOAuth2App("throttled-1"), newOAuth2App("throttled-2"))
		time.Sleep(time.Minute)
		e.create(newOAuth2App("healthy"))
		time.Sleep(12 * time.Hour)
		return e.divergence()
	}))
}

// If a secret is renamed, the old one must stay until the new one exists.
func TestSecretRename_KeepsCredentialsDuringFault(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.create(newOAuth2App("web"))
		time.Sleep(settleTime)
		e.authentik.inject(&fault{
			match: requestTo(http.MethodGet, "setup_urls"),
			apply: respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		})
		e.updateOAuth2App("web", func(app *authentikv1alpha1.AuthentikOAuth2Application) {
			app.Spec.Secret.Name = "renamed"
		})
		time.Sleep(time.Hour)
		if e.secret("web-oauth") == nil && e.secret("renamed") == nil {
			return []string{"neither the old nor the new secret exists during the outage"}
		}
		return nil
	}))
}

// If the old secret cannot be deleted once, the operator must try again.
func TestSecretRename_RetriesDelete(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.create(newOAuth2App("web"))
		time.Sleep(settleTime)
		failed := false
		e.setK8sFault(func(verb string, obj client.Object) error {
			if _, isSecret := obj.(*corev1.Secret); isSecret && verb == "delete" && !failed {
				failed = true
				return context.DeadlineExceeded
			}
			return nil
		})
		e.updateOAuth2App("web", func(app *authentikv1alpha1.AuthentikOAuth2Application) {
			app.Spec.Secret.Name = "renamed"
		})
		time.Sleep(settleTime)
		if e.secret("web-oauth") != nil {
			return []string{"the old secret with live credentials still exists"}
		}
		return nil
	}))
}

// maxAttemptsPerHour is generous: the backoff allows 12.
const maxAttemptsPerHour = 60

// Every status update triggers a new reconcile. An error message that differs
// each time therefore bypasses the backoff.
func TestVaryingErrors_DoNotBypassBackoff(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		// The text of a connection error contains the local port, which is new each time.
		port := 30000
		e.authentik.inject(&fault{match: anyRequest, apply: func(*http.Request, func() *http.Response) (*http.Response, error) {
			port++
			return nil, &net.OpError{
				Op: "read", Net: "tcp", Err: syscall.ECONNRESET,
				Source: &net.TCPAddr{IP: net.IPv4(10, 0, 0, 2), Port: port},
				Addr:   &net.TCPAddr{IP: net.IPv4(10, 0, 0, 1), Port: 443},
			}
		}})
		e.create(newOAuth2App("web"))
		time.Sleep(time.Hour)
		if got := len(op.reconcileTimes("web")); got > maxAttemptsPerHour {
			return []string{fmt.Sprintf("%d reconciles in one hour, want at most %d", got, maxAttemptsPerHour)}
		}
		return nil
	}))
}

// The delay between attempts doubles with each failure, up to 10 minutes.
func TestOutage_UsesConfiguredBackoff(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		e.authentik.inject(&fault{
			match: anyRequest, apply: respond(http.StatusForbidden, "application/json", `{"detail":"Token invalid"}`),
		})
		e.create(newOAuth2App("web"))
		time.Sleep(12 * time.Hour)

		times := op.reconcileTimes("web")
		var longest time.Duration
		firstMinute := 0
		for i, at := range times {
			if at.Sub(times[0]) < time.Minute {
				firstMinute++
			}
			if i > 0 {
				longest = max(longest, at.Sub(times[i-1]))
			}
		}
		if longest > 11*time.Minute {
			return []string{fmt.Sprintf("%d attempts in the first minute, then up to %v between attempts, want at most 10m",
				firstMinute, longest.Round(time.Second))}
		}
		return nil
	}))
}

// NewClient limits requests to 10 per second with a burst of 20.
func TestManyResources_RespectRateLimit(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		for i := range 100 {
			e.create(newOAuth2App(fmt.Sprintf("app-%d", i)))
		}
		op := e.startOperator()
		defer op.stop()
		time.Sleep(settleTime)

		times := e.authentik.requestTimes()
		peak := 0
		for i, j := 0, 0; j < len(times); j++ {
			for times[j].Sub(times[i]) >= time.Second {
				i++
			}
			peak = max(peak, j-i+1)
		}
		if peak > 30 {
			return []string{fmt.Sprintf("peak of %d requests in one second, want at most 30", peak)}
		}
		return nil
	}))
}

// The kubelet stops waiting for a probe after 1 second, because the chart does
// not set timeoutSeconds. The check must answer in that time, also when
// Authentik does not, and must tolerate an outage for the grace period.
func TestReadinessCheck_AnswersWithinProbeTimeout(t *testing.T) {
	const gracePeriod = time.Minute
	requireNone(t, simulate(t, func(e *env) (violations []string) {
		c, err := authentik.NewClient(authentikURL, "token")
		if err != nil {
			e.t.Fatal(err)
		}
		checker := authentik.NewReadinessChecker(c, gracePeriod)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() { _ = checker.Start(ctx) }()

		check := func(when string, wantReady bool) {
			start := time.Now()
			err := checker.Check(nil)
			if d := time.Since(start); d > 0 {
				violations = append(violations, fmt.Sprintf("%s: the check took %v", when, d))
			}
			if (err == nil) != wantReady {
				violations = append(violations, fmt.Sprintf("%s: the check returned %v, want ready=%v", when, err, wantReady))
			}
		}

		time.Sleep(10 * gracePeriod)
		check("healthy", true)
		remove := e.authentik.inject(&fault{match: anyRequest, apply: hang})
		time.Sleep(gracePeriod / 2)
		check("within the grace period", true)
		time.Sleep(gracePeriod)
		check("after the grace period", false)
		remove()
		time.Sleep(gracePeriod)
		check("recovered", true)
		return violations
	}))
}

// In a rolling update the new pod registers the event webhook before the old
// pod shuts down. Authentik can also be down when a pod starts.
func TestRollingUpdate_KeepsEventWebhook(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		startPod := func() (stop func()) {
			c, err := authentik.NewClient(authentikURL, "token")
			if err != nil {
				e.t.Fatal(err)
			}
			registrar := &webhook.Registrar{Register: func(ctx context.Context) error {
				return c.EnsureEventWebhookConfig(ctx, "http://operator/webhook", "")
			}}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			go func() {
				defer close(done)
				_ = registrar.Start(ctx)
			}()
			return func() { cancel(); <-done }
		}

		remove := e.authentik.inject(&fault{
			match: anyRequest, apply: respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		})
		stopOld := startPod()
		time.Sleep(10 * time.Minute)
		remove()
		time.Sleep(time.Minute)
		stopNew := startPod()
		defer stopNew()
		time.Sleep(time.Minute)
		stopOld()
		if n := len(e.authentik.named["events/transports"]); n != 1 {
			return []string{fmt.Sprintf("Authentik has %d event transports after the update, want 1", n)}
		}
		return nil
	}))
}

// Every resource must be reconciled after an event, also when there are more
// resources than the event channel has room for.
func TestEventWebhook_ReachesEveryResource(t *testing.T) {
	const apps = 200
	requireNone(t, simulate(t, func(e *env) []string {
		for i := range apps {
			e.create(newOAuth2App(fmt.Sprintf("app-%d", i)))
		}
		e.requeueDelay = 24 * time.Hour // Only the event can cause a reconcile.
		op := e.startOperator()
		defer op.stop()
		time.Sleep(time.Hour)
		sent := time.Now()
		op.receiver.ServeHTTP(httptest.NewRecorder(),
			httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"body":"model_updated"}`)))
		time.Sleep(time.Hour)

		missed := 0
		for i := range apps {
			times := op.reconcileTimes(fmt.Sprintf("app-%d", i))
			if !times[len(times)-1].After(sent.Add(-time.Nanosecond)) {
				missed++
			}
		}
		if missed > 0 {
			return []string{fmt.Sprintf("%d of %d resources were not reconciled after the event", missed, apps)}
		}
		return nil
	}))
}

// A proxy can answer 200 without a body. The client must return an error.
func TestEmptyResponse_ReturnsError(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) (violations []string) {
		e.authentik.inject(&fault{match: anyRequest, apply: respond(http.StatusOK, "application/json", "")})
		c, err := authentik.NewClient(authentikURL, "token")
		if err != nil {
			e.t.Fatal(err)
		}
		defer func() {
			if r := recover(); r != nil {
				violations = []string{fmt.Sprintf("the client panicked: %v", r)}
			}
		}()
		if _, err := c.GetOAuth2ProviderByName(context.Background(), "web-provider"); err == nil {
			return []string{"the client reported success"}
		}
		return nil
	}))
}
