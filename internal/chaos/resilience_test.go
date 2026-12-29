package chaos

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	authentikv1alpha1 "github.com/JeffResc/authentik-k8s-operator/api/v1alpha1"
)

// createOneOfEach creates one resource of every kind the operator manages.
func createOneOfEach(e *env) {
	e.create(newOAuth2App("web", "staff"), newSAMLApp("legacy", "admins"), newGroup("team"))
}

func TestBaseline_ConvergesAndCleansUp(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		createOneOfEach(e)
		time.Sleep(settleTime)
		violations := e.divergence()
		e.delete(newOAuth2App("web"), newSAMLApp("legacy"), newGroup("team"))
		time.Sleep(settleTime)
		return append(violations, e.divergence()...)
	}))
}

// TestAuthentikFaults_ConvergesAfterRecovery applies one fault to every
// request for an hour, while resources are created, and then removes it.
func TestAuthentikFaults_ConvergesAfterRecovery(t *testing.T) {
	for name, apply := range map[string]applyFunc{
		"500":              respond(http.StatusInternalServerError, "text/plain", "error"),
		"503 maintenance":  respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		"429":              respond(http.StatusTooManyRequests, "text/plain", "slow down"),
		"403 bad token":    respond(http.StatusForbidden, "application/json", `{"detail":"Token invalid"}`),
		"404 from ingress": respond(http.StatusNotFound, "text/plain", "404 page not found"),
		"200 html":         respond(http.StatusOK, "text/html", "<html>login</html>"),
		"200 empty object": respond(http.StatusOK, "application/json", "{}"),
		"200 empty body":   respond(http.StatusOK, "application/json", ""),
		"truncated body":   truncateBody,
		"commit then 502":  commitThenFail,
		"connection refused": func(*http.Request, func() *http.Response) (*http.Response, error) {
			return nil, errors.New("dial tcp 10.0.0.1:443: connect: connection refused")
		},
	} {
		t.Run(name, func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				op := e.startOperator()
				defer op.stop()
				remove := e.authentik.inject(&fault{match: anyRequest, apply: apply})
				createOneOfEach(e)
				time.Sleep(time.Hour)
				remove()
				time.Sleep(settleTime)
				return e.divergence()
			}))
		})
	}
}

// TestAuthentikFaults_KeepSecretIntact applies a fault to healthy
// applications. Workloads must keep working credentials during the outage.
func TestAuthentikFaults_KeepSecretIntact(t *testing.T) {
	for name, apply := range map[string]applyFunc{
		"503":              respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		"404 from ingress": respond(http.StatusNotFound, "text/plain", "404 page not found"),
		"200 empty object": respond(http.StatusOK, "application/json", "{}"),
		"200 empty body":   respond(http.StatusOK, "application/json", ""),
		"truncated body":   truncateBody,
	} {
		t.Run(name, func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				op := e.startOperator()
				defer op.stop()
				createOneOfEach(e)
				time.Sleep(settleTime)
				before := fmt.Sprint(e.secret("web-oauth"), e.secret("legacy-saml"))
				e.authentik.inject(&fault{match: anyRequest, apply: apply})
				time.Sleep(time.Hour)
				if after := fmt.Sprint(e.secret("web-oauth"), e.secret("legacy-saml")); after != before {
					return []string{"secrets changed during the outage"}
				}
				return nil
			}))
		})
	}
}

// TestLostResponses loses the response of each write once, after Authentik
// stored it. The HTTP client then repeats the write.
func TestLostResponses(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				op := e.startOperator()
				defer op.stop()
				for _, path := range []string{"oauth2", "saml", "applications", "groups", "bindings"} {
					e.authentik.inject(&fault{match: requestTo(method, path), apply: commitThenFail, limit: 1})
				}
				createOneOfEach(e)
				time.Sleep(settleTime)
				violations := e.divergence()
				e.delete(newOAuth2App("web"), newSAMLApp("legacy"), newGroup("team"))
				time.Sleep(settleTime)
				return append(violations, e.divergence()...)
			}))
		})
	}
}

// TestKubernetesWriteFailures rejects every second Kubernetes write.
func TestKubernetesWriteFailures(t *testing.T) {
	resource := schema.GroupResource{Resource: "test"}
	for name, err := range map[string]error{
		"conflict":    apierrors.NewConflict(resource, "test", errors.New("object was modified")),
		"timeout":     apierrors.NewServerTimeout(resource, "write", 1),
		"unavailable": apierrors.NewServiceUnavailable("etcd leader changed"),
	} {
		t.Run(name, func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string {
				createOneOfEach(e)
				var writes atomic.Int64
				e.setK8sFault(func(string, client.Object) error {
					if writes.Add(1)%2 == 1 {
						return err
					}
					return nil
				})
				op := e.startOperator()
				defer op.stop()
				time.Sleep(settleTime)
				e.setK8sFault(nil)
				time.Sleep(settleTime)
				return e.divergence()
			}))
		})
	}
}

// TestDriftIsRepaired changes and deletes managed objects behind the operator's back.
func TestDriftIsRepaired(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		op := e.startOperator()
		defer op.stop()
		createOneOfEach(e)
		time.Sleep(settleTime)

		s := &corev1.Secret{}
		if err := e.k8s.Get(t.Context(), key("web-oauth"), s); err != nil {
			e.t.Fatal(err)
		}
		e.delete(s)
		e.authentik.mu.Lock()
		e.authentik.apps = nil
		e.authentik.bindings = nil
		e.authentik.saml = nil
		e.authentik.mu.Unlock()

		time.Sleep(settleTime)
		return e.divergence()
	}))
}

// TestTwoActiveOperators runs two operators at once, as after a network
// partition of the leader.
func TestTwoActiveOperators(t *testing.T) {
	requireNone(t, simulate(t, func(e *env) []string {
		a, b := e.startOperator(), e.startOperator()
		createOneOfEach(e)
		time.Sleep(settleTime)
		a.stop()
		time.Sleep(settleTime)
		b.stop()
		return e.divergence()
	}))
}

// crashAt runs scenario with an operator that dies directly after step n and
// reports whether step n was reached. A step is an Authentik request or a
// Kubernetes write.
func crashAt(e *env, n int, scenario func()) (crashed bool) {
	op := e.startOperator()
	steps := 0
	e.onStep(func() {
		e.mu.Lock()
		steps++
		crash := steps == n
		e.mu.Unlock()
		if crash {
			op.kill()
		}
	})
	scenario()
	time.Sleep(crashWindow)
	op.stop()
	e.onStep(nil)
	return steps >= n
}

// sweepCrashPoints runs check once for every step of a scenario, until the
// scenario completes before the crash.
func sweepCrashPoints(t *testing.T, check func(e *env, n int) (violations []string, crashed bool)) []string {
	t.Helper()
	var violations []string
	for n := 1; ; n++ {
		var crashed bool
		found := simulate(t, func(e *env) []string {
			var v []string
			v, crashed = check(e, n)
			return v
		})
		for _, v := range found {
			violations = append(violations, fmt.Sprintf("crash after step %d: %s", n, v))
		}
		if !crashed {
			if n <= 3 {
				t.Fatalf("the scenario has only %d steps, the sweep tests nothing", n-1)
			}
			t.Logf("tested %d crash points", n-1)
			return violations
		}
		if n > 500 {
			t.Fatal("the scenario never completes")
		}
	}
}

// kinds creates one resource of each kind for the crash sweeps.
var kinds = map[string]func() client.Object{
	"oauth2": func() client.Object { return newOAuth2App("web", "staff") },
	"saml":   func() client.Object { return newSAMLApp("web", "staff") },
	"group":  func() client.Object { return newGroup("team") },
}

func TestCrashDuringCreate_ConvergesAfterRestart(t *testing.T) {
	for kind, newObject := range kinds {
		t.Run(kind, func(t *testing.T) {
			requireNone(t, sweepCrashPoints(t, func(e *env, n int) ([]string, bool) {
				crashed := crashAt(e, n, func() { e.create(newObject()) })
				op := e.startOperator()
				defer op.stop()
				time.Sleep(crashWindow)
				return e.divergence(), crashed
			}))
		})
	}
}

func TestCrashDuringDelete_CleansUpAfterRestart(t *testing.T) {
	for kind, newObject := range kinds {
		t.Run(kind, func(t *testing.T) {
			requireNone(t, sweepCrashPoints(t, func(e *env, n int) ([]string, bool) {
				op := e.startOperator()
				e.create(newObject())
				time.Sleep(time.Minute)
				op.stop()

				e.delete(newObject())
				crashed := crashAt(e, n, func() {})
				op = e.startOperator()
				defer op.stop()
				time.Sleep(crashWindow)
				return e.divergence(), crashed
			}))
		})
	}
}

// TestSoak injects random faults for several hours, while resources are created and
// deleted and the operator restarts. After the faults end, everything must
// converge. Set CHAOS_SEED to replay one seed or CHAOS_SEEDS to run more.
func TestSoak(t *testing.T) {
	first, count := uint64(1), uint64(3)
	if s := os.Getenv("CHAOS_SEEDS"); s != "" {
		count, _ = strconv.ParseUint(s, 10, 64)
	}
	if s := os.Getenv("CHAOS_SEED"); s != "" {
		first, _ = strconv.ParseUint(s, 10, 64)
		count = 1
	}
	if count == 0 {
		t.Fatal("CHAOS_SEED and CHAOS_SEEDS must be numbers")
	}
	for seed := first; seed < first+count; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			requireNone(t, simulate(t, func(e *env) []string { return soak(e, seed) }))
		})
	}
}

func soak(e *env, seed uint64) []string {
	rng := rand.New(rand.NewPCG(seed, seed))
	applies := []applyFunc{
		commitThenFail,
		truncateBody,
		respond(http.StatusServiceUnavailable, "text/html", "<html>starting</html>"),
		respond(http.StatusForbidden, "application/json", `{"detail":"Token invalid"}`),
	}
	k8sErr := apierrors.NewServiceUnavailable("etcd leader changed")

	op := e.startOperator()
	created := 0
	for range 16 {
		// Each half hour has its own fault, which affects some of the requests.
		apply, share := applies[rng.IntN(len(applies))], rng.Float64()
		faultRNG := rand.New(rand.NewPCG(rng.Uint64(), 0))
		roll := func() bool {
			e.mu.Lock()
			defer e.mu.Unlock()
			return faultRNG.Float64() < share
		}
		remove := e.authentik.inject(&fault{match: func(*http.Request) bool { return roll() }, apply: apply})
		e.setK8sFault(nil)
		created++
		name := fmt.Sprintf("soak-%d", created)
		objs := []client.Object{newOAuth2App(name, "staff"), newSAMLApp(name, "admins"), newGroup(name)}
		e.create(objs[created%3])
		// Only delete synced resources: see TestDeleteBeforeFirstSync_LeavesNoOrphans.
		synced := &authentikv1alpha1.AuthentikOAuth2ApplicationList{}
		if err := e.k8s.List(e.t.Context(), synced); err != nil {
			e.t.Fatal(err)
		}
		for _, app := range synced.Items {
			if app.Status.ProviderID != 0 && app.DeletionTimestamp.IsZero() && rng.IntN(4) == 0 {
				e.delete(&app)
			}
		}
		e.setK8sFault(func(string, client.Object) error {
			if roll() {
				return k8sErr
			}
			return nil
		})
		time.Sleep(time.Duration(rng.IntN(1800)) * time.Second)
		if rng.IntN(4) == 0 {
			op.stop()
			op = e.startOperator()
		}
		remove()
	}
	defer func() { op.stop() }()

	e.setK8sFault(nil)
	time.Sleep(time.Hour)
	return e.divergence()
}
