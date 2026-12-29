// Package chaos runs the operator against a fake Authentik and a fake
// Kubernetes API while faults are injected, and checks that it converges.
//
// The tests use the real reconcilers, the real Authentik client with its
// retries and rate limiter, and the real controller-runtime work queue. They
// run in a testing/synctest bubble: time is virtual, so an outage of several
// hours takes milliseconds.
//
// Two things are not simulated: Kubernetes reads are not served from an
// informer cache, so they are never stale, and admission webhooks do not run.
package chaos

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"

	authentikv1alpha1 "github.com/JeffResc/authentik-k8s-operator/api/v1alpha1"
	"github.com/JeffResc/authentik-k8s-operator/internal/authentik"
	"github.com/JeffResc/authentik-k8s-operator/internal/controller"
	"github.com/JeffResc/authentik-k8s-operator/internal/webhook"
)

const (
	namespace    = "default"
	authentikURL = "https://authentik.test"
	// settleTime is enough for several drift-detection cycles.
	settleTime = 30 * time.Minute
	// crashWindow is enough for one sync and one drift-detection cycle.
	crashWindow = 6 * time.Minute
)

func TestMain(m *testing.M) {
	ctrl.SetLogger(logr.Discard())
	slog.SetDefault(slog.New(slog.DiscardHandler))
	os.Exit(m.Run())
}

// env is one simulated cluster together with its Authentik instance.
type env struct {
	t         *testing.T
	authentik *fakeAuthentik
	k8s       client.WithWatch
	// requeueDelay is the drift-detection interval of the operator.
	requeueDelay time.Duration

	mu sync.Mutex
	// k8sFault can fail a Kubernetes write before it is stored.
	k8sFault func(verb string, obj client.Object) error
	// afterWrite is called after a Kubernetes write was stored.
	afterWrite func()
}

// simulate runs f with a new env in a synctest bubble and returns the
// violations f found.
func simulate(t *testing.T, f func(e *env) []string) []string {
	t.Helper()
	var violations []string
	synctest.Test(t, func(t *testing.T) {
		scheme := runtime.NewScheme()
		if err := clientgoscheme.AddToScheme(scheme); err != nil {
			t.Fatal(err)
		}
		if err := authentikv1alpha1.AddToScheme(scheme); err != nil {
			t.Fatal(err)
		}

		e := &env{t: t, authentik: newFakeAuthentik(), requeueDelay: controller.DefaultRequeueDelay}
		e.k8s = fake.NewClientBuilder().WithScheme(scheme).
			WithStatusSubresource(
				&authentikv1alpha1.AuthentikOAuth2Application{},
				&authentikv1alpha1.AuthentikSAMLApplication{},
				&authentikv1alpha1.AuthentikGroup{},
			).
			WithInterceptorFuncs(e.interceptors()).
			Build()

		// authentik.NewClient always builds on http.DefaultTransport.
		original := http.DefaultTransport
		http.DefaultTransport = e.authentik
		defer func() { http.DefaultTransport = original }()

		violations = f(e)
	})
	return violations
}

func (e *env) interceptors() interceptor.Funcs {
	write := func(ctx context.Context, verb string, obj client.Object, do func() error) error {
		if err := ctx.Err(); err != nil {
			return err // The process that made this call is dead.
		}
		e.mu.Lock()
		k8sFault, afterWrite := e.k8sFault, e.afterWrite
		e.mu.Unlock()
		if k8sFault != nil {
			if err := k8sFault(verb, obj); err != nil {
				return err
			}
		}
		if err := do(); err != nil {
			return err
		}
		if afterWrite != nil {
			afterWrite()
		}
		return nil
	}
	return interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			return write(ctx, "create", obj, func() error { return c.Create(ctx, obj, opts...) })
		},
		Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			return write(ctx, "update", obj, func() error { return c.Update(ctx, obj, opts...) })
		},
		Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			return write(ctx, "delete", obj, func() error { return c.Delete(ctx, obj, opts...) })
		},
		SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
			return write(ctx, "status", obj, func() error { return c.SubResource(sub).Update(ctx, obj, opts...) })
		},
	}
}

func (e *env) setK8sFault(f func(verb string, obj client.Object) error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.k8sFault = f
}

// onStep calls f after every Authentik request and every Kubernetes write.
func (e *env) onStep(f func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.afterWrite = f
	e.authentik.faultMu.Lock()
	defer e.authentik.faultMu.Unlock()
	e.authentik.afterRequest = f
}

// --- Operator process ---

// operator is one running operator process.
type operator struct {
	kill context.CancelFunc // stops the process without waiting
	wg   sync.WaitGroup

	mu         sync.Mutex
	reconciles map[types.NamespacedName][]time.Time
	receiver   *webhook.Receiver
}

// stop kills the process and waits until all its goroutines are done.
func (o *operator) stop() {
	o.kill()
	o.wg.Wait()
}

func (o *operator) reconcileTimes(name string) []time.Time {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.reconciles[key(name)])
}

// startOperator starts the three controllers with the options that
// SetupWithManager and cmd/main.go use.
func (e *env) startOperator() *operator {
	e.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	op := &operator{kill: cancel, reconciles: map[types.NamespacedName][]time.Time{}}

	akClient, err := authentik.NewClient(authentikURL, "token")
	if err != nil {
		e.t.Fatal(err)
	}
	newClient := func(string, string) (authentik.Client, error) { return akClient, nil }
	oauth2Events := make(chan event.GenericEvent, 100)
	samlEvents := make(chan event.GenericEvent, 100)
	groupEvents := make(chan event.GenericEvent, 100)
	op.receiver = webhook.NewReceiver(e.k8s, webhook.Channels{OAuth2: oauth2Events, SAML: samlEvents, Group: groupEvents}, "")

	e.startController(ctx, op, "oauth2", &authentikv1alpha1.AuthentikOAuth2ApplicationList{}, oauth2Events,
		&controller.AuthentikOAuth2ApplicationReconciler{
			Client: e.k8s, Scheme: e.k8s.Scheme(), Recorder: &events.FakeRecorder{}, AuthentikURL: authentikURL,
			AuthentikToken: "token", RequeueDelay: e.requeueDelay, NewAuthentikClient: newClient,
		})
	e.startController(ctx, op, "saml", &authentikv1alpha1.AuthentikSAMLApplicationList{}, samlEvents,
		&controller.AuthentikSAMLApplicationReconciler{
			Client: e.k8s, Scheme: e.k8s.Scheme(), Recorder: &events.FakeRecorder{}, AuthentikURL: authentikURL,
			AuthentikToken: "token", RequeueDelay: e.requeueDelay, NewAuthentikClient: newClient,
		})
	e.startController(ctx, op, "group", &authentikv1alpha1.AuthentikGroupList{}, groupEvents,
		&controller.AuthentikGroupReconciler{
			Client: e.k8s, Scheme: e.k8s.Scheme(), Recorder: &events.FakeRecorder{}, AuthentikURL: authentikURL,
			AuthentikToken: "token", RequeueDelay: e.requeueDelay, NewAuthentikClient: newClient,
		})
	return op
}

func (e *env) startController(ctx context.Context, op *operator, name string, list client.ObjectList, eventChan <-chan event.GenericEvent, r reconcile.Reconciler) {
	e.t.Helper()
	skipNameValidation := true
	opts := controller.Options()
	opts.SkipNameValidation = &skipNameValidation
	opts.Reconciler = reconcile.Func(func(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
		op.mu.Lock()
		op.reconciles[req.NamespacedName] = append(op.reconciles[req.NamespacedName], time.Now())
		op.mu.Unlock()
		return r.Reconcile(ctx, req)
	})
	c, err := ctrlcontroller.NewUnmanaged(name, opts)
	if err != nil {
		e.t.Fatal(err)
	}

	kind := strings.TrimSuffix(list.GetObjectKind().GroupVersionKind().Kind, "List")
	if kind == "" {
		gvk, err := e.k8s.GroupVersionKindFor(list)
		if err != nil {
			e.t.Fatal(err)
		}
		kind = strings.TrimSuffix(gvk.Kind, "List")
	}
	for _, src := range []source.Source{
		e.watchSource(op, list, controller.ResourcePredicate, func(o client.Object) string { return o.GetName() }),
		e.watchSource(op, &corev1.SecretList{}, predicate.Funcs{}, func(o client.Object) string {
			if ref := metav1.GetControllerOf(o); ref != nil && ref.Kind == kind {
				return ref.Name
			}
			return ""
		}),
		source.Channel(eventChan, &handler.EnqueueRequestForObject{}),
	} {
		if err := c.Watch(src); err != nil {
			e.t.Fatal(err)
		}
	}

	op.wg.Go(func() {
		if err := c.Start(ctx); err != nil {
			e.t.Errorf("controller %s: %v", name, err)
		}
	})
}

// watchSource enqueues the owner of every listed or changed object, like an
// informer does. Updates that change nothing are dropped, because a real API
// server does not emit an event for them.
func (e *env) watchSource(op *operator, list client.ObjectList, filter predicate.Predicate, owner func(client.Object) string) source.Source {
	return source.Func(func(ctx context.Context, queue workqueue.TypedRateLimitingInterface[reconcile.Request]) error {
		enqueue := func(o client.Object) {
			if name := owner(o); name != "" {
				queue.Add(reconcile.Request{NamespacedName: key(name)})
			}
		}
		w, err := e.k8s.Watch(ctx, list)
		if err != nil {
			return err
		}
		if err := e.k8s.List(ctx, list); err != nil {
			return err
		}
		if err := meta.EachListItem(list, func(o runtime.Object) error {
			enqueue(o.(client.Object))
			return nil
		}); err != nil {
			return err
		}

		op.wg.Go(func() {
			defer w.Stop()
			seen := map[string]client.Object{}
			for {
				select {
				case <-ctx.Done():
					return
				case evt := <-w.ResultChan():
					o := evt.Object.DeepCopyObject().(client.Object)
					o.SetResourceVersion("")
					old := seen[o.GetName()]
					seen[o.GetName()] = o
					if evt.Type == watch.Modified && old != nil &&
						(equality.Semantic.DeepEqual(old, o) || !filter.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: o})) {
						continue
					}
					enqueue(o)
				}
			}
		})
		return nil
	})
}

// --- Custom resources ---

func key(name string) types.NamespacedName {
	return types.NamespacedName{Namespace: namespace, Name: name}
}

func newOAuth2App(name string, groups ...string) *authentikv1alpha1.AuthentikOAuth2Application {
	return &authentikv1alpha1.AuthentikOAuth2Application{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, UID: types.UID("uid-" + name)},
		Spec: authentikv1alpha1.AuthentikOAuth2ApplicationSpec{
			ApplicationBaseSpec: authentikv1alpha1.ApplicationBaseSpec{Name: name, GroupBindings: groups},
			Provider: authentikv1alpha1.OAuth2ProviderSpec{
				AuthorizationFlow: "authorize", InvalidationFlow: "invalidate",
				RedirectURIs: []string{"https://" + name + ".test/callback"}, Scopes: []string{"openid"},
			},
		},
	}
}

func newSAMLApp(name string, groups ...string) *authentikv1alpha1.AuthentikSAMLApplication {
	return &authentikv1alpha1.AuthentikSAMLApplication{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, UID: types.UID("uid-" + name)},
		Spec: authentikv1alpha1.AuthentikSAMLApplicationSpec{
			ApplicationBaseSpec: authentikv1alpha1.ApplicationBaseSpec{Name: name, GroupBindings: groups},
			Provider: authentikv1alpha1.SAMLProviderSpec{
				AuthorizationFlow: "authorize", InvalidationFlow: "invalidate", ACSUrl: "https://" + name + ".test/acs",
			},
		},
	}
}

func newGroup(name string) *authentikv1alpha1.AuthentikGroup {
	return &authentikv1alpha1.AuthentikGroup{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, UID: types.UID("uid-" + name)},
	}
}

func (e *env) create(objs ...client.Object) {
	e.t.Helper()
	for _, o := range objs {
		o.SetGeneration(1)
		if err := e.k8s.Create(context.Background(), o); err != nil {
			e.t.Fatal(err)
		}
	}
}

func (e *env) delete(objs ...client.Object) {
	e.t.Helper()
	for _, o := range objs {
		if err := e.k8s.Delete(context.Background(), o); err != nil {
			e.t.Fatal(err)
		}
	}
}

// updateOAuth2App changes the spec of an existing application.
func (e *env) updateOAuth2App(name string, change func(*authentikv1alpha1.AuthentikOAuth2Application)) {
	e.t.Helper()
	app := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := e.k8s.Get(context.Background(), key(name), app); err != nil {
		e.t.Fatal(err)
	}
	change(app)
	app.Generation++ // The fake client does not do this.
	if err := e.k8s.Update(context.Background(), app); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) secret(name string) map[string][]byte {
	s := &corev1.Secret{}
	if err := e.k8s.Get(context.Background(), key(name), s); err != nil {
		return nil
	}
	return s.Data
}

// --- Invariants ---

// divergence compares the whole of Authentik and Kubernetes with the custom
// resources and returns every difference.
func (e *env) divergence() []string {
	e.t.Helper()
	ctx := context.Background()
	var out []string
	report := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }

	apps, providers := 0, map[string]int{}
	checkApp := func(kind, name string, bindings []string, conditions []metav1.Condition, items *[]object) object {
		apps++
		providers[kind]++
		if !meta.IsStatusConditionTrue(conditions, authentikv1alpha1.ConditionTypeReady) {
			report("%s %s is not Ready", kind, name)
		}
		found := e.authentik.find(items, "name", name+"-provider")
		app := e.authentik.find(&e.authentik.apps, "slug", name)
		if len(found) != 1 || len(app) != 1 {
			report("%s %s has %d providers and %d applications in Authentik, want 1 and 1", kind, name, len(found), len(app))
			return nil
		}
		if str(app[0]["provider"]) != str(found[0]["pk"]) {
			report("%s %s: application uses provider %v, want %v", kind, name, app[0]["provider"], found[0]["pk"])
		}
		want := slices.Sorted(slices.Values(bindings))
		if got := e.authentik.boundGroups(name); !slices.Equal(got, want) {
			report("%s %s is bound to groups %v, want %v", kind, name, got, want)
		}
		return found[0]
	}

	oauth2 := &authentikv1alpha1.AuthentikOAuth2ApplicationList{}
	saml := &authentikv1alpha1.AuthentikSAMLApplicationList{}
	groups := &authentikv1alpha1.AuthentikGroupList{}
	for _, l := range []client.ObjectList{oauth2, saml, groups} {
		if err := e.k8s.List(ctx, l); err != nil {
			e.t.Fatal(err)
		}
	}

	for _, a := range oauth2.Items {
		provider := checkApp("oauth2", a.Name, a.Spec.GroupBindings, a.Status.Conditions, &e.authentik.oauth2)
		if s := e.secret(a.GetSecretName()); provider != nil &&
			(string(s["client-id"]) != provider["client_id"] || string(s["client-secret"]) != provider["client_secret"]) {
			report("oauth2 %s: secret does not match the credentials in Authentik", a.Name)
		}
	}
	for _, a := range saml.Items {
		provider := checkApp("saml", a.Name, a.Spec.GroupBindings, a.Status.Conditions, &e.authentik.saml)
		if provider != nil && len(e.secret(a.GetSecretName())) == 0 {
			report("saml %s: secret is missing", a.Name)
		}
	}
	for _, g := range groups.Items {
		if !meta.IsStatusConditionTrue(g.Status.Conditions, authentikv1alpha1.ConditionTypeReady) {
			report("group %s is not Ready", g.Name)
		}
		if n := len(e.authentik.find(&e.authentik.groups, "name", g.Name)); n != 1 {
			report("group %s exists %d times in Authentik, want 1", g.Name, n)
		}
	}

	e.authentik.mu.Lock()
	defer e.authentik.mu.Unlock()
	orphans := func(what string, got, want int) {
		if got > want {
			report("%d orphaned %s in Authentik", got-want, what)
		}
	}
	orphans("applications", len(e.authentik.apps), apps)
	orphans("OAuth2 providers", len(e.authentik.oauth2), providers["oauth2"])
	orphans("SAML providers", len(e.authentik.saml), providers["saml"])
	orphans("groups", len(e.authentik.groups), len(groups.Items)+len(newFakeAuthentik().groups))
	return out
}

// requireNone fails the test for every violation.
func requireNone(t *testing.T, violations []string) {
	t.Helper()
	for _, v := range violations {
		t.Error(v)
	}
}
