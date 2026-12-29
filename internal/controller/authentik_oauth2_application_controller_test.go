package controller

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	authentikv1alpha1 "github.com/JeffResc/authentik-k8s-operator/api/v1alpha1"
	"github.com/JeffResc/authentik-k8s-operator/internal/authentik"
)

func isTemporaryName(name string) bool { return strings.HasPrefix(name, "creating_") }

// mockClient implements authentik.Client for testing.
type mockClient struct {
	// Objects that have the temporary name of the resource under test.
	incompleteProviderRes     *authentik.ProviderInfo
	incompleteSAMLProviderRes *authentik.SAMLProviderInfo
	incompleteAppRes          *authentik.ApplicationInfo

	healthCheckErr       error
	getProviderByNameRes *authentik.ProviderInfo
	getProviderByNameErr error
	getProviderByIDRes   *authentik.ProviderInfo
	getProviderByIDErr   error
	createProviderRes    *authentik.ProviderInfo
	createProviderErr    error
	updateProviderRes    *authentik.ProviderInfo
	updateProviderErr    error
	deleteProviderErr    error
	getProviderURLsRes   *authentik.ProviderURLs
	getProviderURLsErr   error
	getAppBySlugRes      *authentik.ApplicationInfo
	getAppBySlugErr      error
	createAppRes         *authentik.ApplicationInfo
	createAppErr         error
	updateAppRes         *authentik.ApplicationInfo
	updateAppErr         error
	deleteAppErr         error
	syncBindingsErr      error
	syncBindingsCalls    [][]string
	hasActiveBindingsRes bool
	hasActiveBindingsErr error
	detachProviderCalls  []string

	// SAML provider fields
	getSAMLProviderByNameRes *authentik.SAMLProviderInfo
	getSAMLProviderByNameErr error
	getSAMLProviderByIDRes   *authentik.SAMLProviderInfo
	getSAMLProviderByIDErr   error
	createSAMLProviderRes    *authentik.SAMLProviderInfo
	createSAMLProviderErr    error
	updateSAMLProviderRes    *authentik.SAMLProviderInfo
	updateSAMLProviderErr    error
	deleteSAMLProviderErr    error
	getSAMLMetadataRes       string
	getSAMLMetadataErr       error

	// Group fields
	getGroupByUIDRes    *authentik.GroupInfo
	getGroupByUIDErr    error
	getGroupByNameRes   *authentik.GroupInfo
	getGroupByNameErr   error
	createGroupRes      *authentik.GroupInfo
	createGroupErr      error
	updateGroupRes      *authentik.GroupInfo
	updateGroupErr      error
	isGroupBoundRes     bool
	isGroupBoundErr     error
	deleteGroupErr      error
	createGroupCalls    int
	updateGroupCalls    int
	deleteGroupCalls    int
	lastUpdatedGroupUID string
	lastGroupOpts       *authentik.GroupOptions
}

func (m *mockClient) HealthCheck(context.Context) error {
	return m.healthCheckErr
}

func (m *mockClient) GetOAuth2ProviderByName(_ context.Context, name string) (*authentik.ProviderInfo, error) {
	if isTemporaryName(name) {
		return m.incompleteProviderRes, nil
	}
	return m.getProviderByNameRes, m.getProviderByNameErr
}

func (m *mockClient) GetOAuth2ProviderByID(context.Context, int32) (*authentik.ProviderInfo, error) {
	return m.getProviderByIDRes, m.getProviderByIDErr
}

func (m *mockClient) CreateOAuth2Provider(_ context.Context, _ string, _ *authentik.OAuth2ProviderOptions) (*authentik.ProviderInfo, error) {
	return m.createProviderRes, m.createProviderErr
}

func (m *mockClient) UpdateOAuth2Provider(_ context.Context, _ int32, _ string, _ *authentik.OAuth2ProviderOptions) (*authentik.ProviderInfo, error) {
	if m.updateProviderRes == nil && m.updateProviderErr == nil {
		return m.createProviderRes, nil // the final step of a create
	}
	return m.updateProviderRes, m.updateProviderErr
}

func (m *mockClient) DeleteOAuth2Provider(context.Context, int32) error {
	return m.deleteProviderErr
}

func (m *mockClient) GetOAuth2ProviderURLs(context.Context, int32) (*authentik.ProviderURLs, error) {
	return m.getProviderURLsRes, m.getProviderURLsErr
}

func (m *mockClient) GetSAMLProviderByName(_ context.Context, name string) (*authentik.SAMLProviderInfo, error) {
	if isTemporaryName(name) {
		return m.incompleteSAMLProviderRes, nil
	}
	return m.getSAMLProviderByNameRes, m.getSAMLProviderByNameErr
}

func (m *mockClient) GetSAMLProviderByID(context.Context, int32) (*authentik.SAMLProviderInfo, error) {
	return m.getSAMLProviderByIDRes, m.getSAMLProviderByIDErr
}

func (m *mockClient) CreateSAMLProvider(_ context.Context, _ string, _ *authentik.SAMLProviderOptions) (*authentik.SAMLProviderInfo, error) {
	return m.createSAMLProviderRes, m.createSAMLProviderErr
}

func (m *mockClient) UpdateSAMLProvider(_ context.Context, _ int32, _ string, _ *authentik.SAMLProviderOptions) (*authentik.SAMLProviderInfo, error) {
	if m.updateSAMLProviderRes == nil && m.updateSAMLProviderErr == nil {
		return m.createSAMLProviderRes, nil // the final step of a create
	}
	return m.updateSAMLProviderRes, m.updateSAMLProviderErr
}

func (m *mockClient) DeleteSAMLProvider(context.Context, int32) error {
	return m.deleteSAMLProviderErr
}

func (m *mockClient) GetSAMLProviderMetadata(context.Context, int32) (string, error) {
	return m.getSAMLMetadataRes, m.getSAMLMetadataErr
}

func (m *mockClient) GetApplicationBySlug(_ context.Context, slug string) (*authentik.ApplicationInfo, error) {
	if isTemporaryName(slug) && m.getAppBySlugErr == nil {
		return m.incompleteAppRes, nil
	}
	return m.getAppBySlugRes, m.getAppBySlugErr
}

func (m *mockClient) CreateApplication(_ context.Context, _ string, _ string, _ int32, _ *authentik.ApplicationOptions) (*authentik.ApplicationInfo, error) {
	return m.createAppRes, m.createAppErr
}

func (m *mockClient) UpdateApplication(_ context.Context, _, _, _ string, _ int32, _ *authentik.ApplicationOptions) (*authentik.ApplicationInfo, error) {
	if m.updateAppRes == nil && m.updateAppErr == nil {
		return m.createAppRes, nil // the final step of a create
	}
	return m.updateAppRes, m.updateAppErr
}

func (m *mockClient) DetachProvider(_ context.Context, slug string) error {
	m.detachProviderCalls = append(m.detachProviderCalls, slug)
	return nil
}

func (m *mockClient) DeleteApplication(context.Context, string) error {
	return m.deleteAppErr
}

func (m *mockClient) SyncGroupBindings(_ context.Context, _ string, groupNames []string) error {
	m.syncBindingsCalls = append(m.syncBindingsCalls, groupNames)
	return m.syncBindingsErr
}

func (m *mockClient) HasActiveBindings(context.Context, string) (bool, error) {
	return m.hasActiveBindingsRes, m.hasActiveBindingsErr
}

func (m *mockClient) GetGroupByUID(context.Context, string) (*authentik.GroupInfo, error) {
	return m.getGroupByUIDRes, m.getGroupByUIDErr
}

func (m *mockClient) GetGroupByName(context.Context, string) (*authentik.GroupInfo, error) {
	return m.getGroupByNameRes, m.getGroupByNameErr
}

func (m *mockClient) CreateGroup(_ context.Context, opts *authentik.GroupOptions) (*authentik.GroupInfo, error) {
	m.createGroupCalls++
	m.lastGroupOpts = opts
	return m.createGroupRes, m.createGroupErr
}

func (m *mockClient) UpdateGroup(_ context.Context, uid string, opts *authentik.GroupOptions) (*authentik.GroupInfo, error) {
	m.updateGroupCalls++
	m.lastUpdatedGroupUID = uid
	m.lastGroupOpts = opts
	return m.updateGroupRes, m.updateGroupErr
}

func (m *mockClient) IsGroupBound(context.Context, string) (bool, error) {
	return m.isGroupBoundRes, m.isGroupBoundErr
}

func (m *mockClient) DeleteGroup(context.Context, string) error {
	m.deleteGroupCalls++
	return m.deleteGroupErr
}

// --- Test helpers ---

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		t.Fatalf("failed to add client-go scheme: %v", err)
	}
	if err := authentikv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("failed to add authentik scheme: %v", err)
	}
	return s
}

func newApp(name, namespace string) *authentikv1alpha1.AuthentikOAuth2Application {
	return &authentikv1alpha1.AuthentikOAuth2Application{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: authentikv1alpha1.AuthentikOAuth2ApplicationSpec{
			ApplicationBaseSpec: authentikv1alpha1.ApplicationBaseSpec{Name: "Test App"},
			Provider: authentikv1alpha1.OAuth2ProviderSpec{
				AuthorizationFlow: "default-auth-flow",
				InvalidationFlow:  "default-inval-flow",
				RedirectURIs:      []string{"https://example.com/callback"},
			},
		},
	}
}

func successMock() *mockClient {
	return &mockClient{
		createProviderRes: &authentik.ProviderInfo{
			ID: 1, Name: "test-app-provider", ClientID: "cid", ClientSecret: "csec",
		},
		createAppRes: &authentik.ApplicationInfo{
			UID: "app-uid", Slug: "test-app", Name: "Test App",
		},
		getProviderURLsRes: &authentik.ProviderURLs{
			Issuer: "https://auth/issuer", Authorize: "https://auth/authorize",
			Token: "https://auth/token", UserInfo: "https://auth/userinfo",
			Logout: "https://auth/logout", JWKS: "https://auth/jwks",
			ProviderInfo: "https://auth/.well-known",
		},
	}
}

func newReconciler(s *runtime.Scheme, app *authentikv1alpha1.AuthentikOAuth2Application, mock *mockClient) *AuthentikOAuth2ApplicationReconciler {
	objs := []runtime.Object{}
	if app != nil {
		objs = append(objs, app)
	}
	fakeClient := fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(objs...).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()

	return &AuthentikOAuth2ApplicationReconciler{
		Client:         fakeClient,
		Scheme:         s,
		Recorder:       events.NewFakeRecorder(10),
		AuthentikURL:   "http://authentik.test",
		AuthentikToken: "test-token",
		RequeueDelay:   DefaultRequeueDelay,
		NewAuthentikClient: func(string, string) (authentik.Client, error) {
			return mock, nil
		},
	}
}

func reqFor(name, namespace string) ctrl.Request {
	return ctrl.Request{
		NamespacedName: types.NamespacedName{Name: name, Namespace: namespace},
	}
}

// --- Tests ---

func TestReconcile_NotFound(t *testing.T) {
	s := newScheme(t)
	r := newReconciler(s, nil, successMock())

	result, err := r.Reconcile(context.Background(), reqFor("nonexistent", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != 0 {
		t.Errorf("expected no requeue for not found, got %+v", result)
	}
}

func TestReconcile_AddsFinalizer(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	r := newReconciler(s, app, successMock())

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == (ctrl.Result{}) {
		t.Error("expected requeue after adding finalizer")
	}

	// Verify finalizer was added
	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get updated app: %v", err)
	}
	found := false
	for _, f := range updated.Finalizers {
		if f == FinalizerName {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected finalizer to be added")
	}
}

func TestReconcile_HappyPath(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	r := newReconciler(s, app, successMock())

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	// Verify status was updated
	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get updated app: %v", err)
	}
	if updated.Status.ProviderID != 1 {
		t.Errorf("expected ProviderID=1, got %d", updated.Status.ProviderID)
	}
	if updated.Status.ApplicationUID != "app-uid" {
		t.Errorf("expected ApplicationUID=%q, got %q", "app-uid", updated.Status.ApplicationUID)
	}
	if updated.Status.ClientID != "cid" {
		t.Errorf("expected ClientID=%q, got %q", "cid", updated.Status.ClientID)
	}
	if updated.Status.SecretName != "test-app-oauth" {
		t.Errorf("expected SecretName=%q, got %q", "test-app-oauth", updated.Status.SecretName)
	}

	// Verify secret was created
	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("failed to get secret: %v", err)
	}
	if string(secret.Data["client-id"]) != "cid" {
		t.Errorf("expected secret client-id=%q, got %q", "cid", string(secret.Data["client-id"]))
	}
}

func TestReconcile_ClientCreationFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	fakeClient := fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(app).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()

	r := &AuthentikOAuth2ApplicationReconciler{
		Client:         fakeClient,
		Scheme:         s,
		Recorder:       events.NewFakeRecorder(10),
		AuthentikURL:   "http://authentik.test",
		AuthentikToken: "test-token",
		RequeueDelay:   DefaultRequeueDelay,
		NewAuthentikClient: func(string, string) (authentik.Client, error) {
			return nil, fmt.Errorf("connection refused")
		},
	}

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for client creation failure")
	}
}

func TestReconcile_ProviderFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderByNameErr = fmt.Errorf("authentik unavailable")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for provider failure")
	}
}

func TestReconcile_ApplicationFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getAppBySlugErr = fmt.Errorf("authentik unavailable")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for application failure")
	}
}

func TestReconcile_SecretFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderURLsErr = fmt.Errorf("failed to get URLs")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for secret failure")
	}
}

func TestReconcile_InvalidTemplate(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Template = "{{ .Invalid"

	r := newReconciler(s, app, successMock())

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("expected nil error for template validation failure, got %v", err)
	}
	if result.RequeueAfter != 0 {
		t.Errorf("expected no requeue for invalid template, got %+v", result)
	}
}

func TestReconcile_UpdateExistingProvider(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	app.Status.ProviderID = 5

	mock := successMock()
	mock.getProviderByIDRes = &authentik.ProviderInfo{ID: 5, Name: "test-app-provider", ClientID: "old-cid"}
	mock.updateProviderRes = &authentik.ProviderInfo{
		ID: 5, Name: "test-app-provider", ClientID: "cid", ClientSecret: "csec",
	}
	r := newReconciler(s, app, mock)

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}
}

func TestReconcile_UpdateExistingApplication(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	app.Status.ApplicationUID = "old-uid"

	mock := successMock()
	mock.getAppBySlugRes = &authentik.ApplicationInfo{UID: "old-uid", Slug: "test-app", Name: "Old Name"}
	mock.updateAppRes = &authentik.ApplicationInfo{UID: "app-uid", Slug: "test-app", Name: "Test App"}
	r := newReconciler(s, app, mock)

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}
}

func TestHandleDeletion_Success(t *testing.T) {
	s := newScheme(t)
	now := metav1.Now()
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.DeletionTimestamp = &now
	app.Status.ProviderID = 42
	app.Status.ApplicationUID = "uid"

	mock := &mockClient{
		getAppBySlugRes:    &authentik.ApplicationInfo{UID: "uid", Slug: "test-app"},
		getProviderByIDRes: &authentik.ProviderInfo{ID: 42},
	}
	r := newReconciler(s, app, mock)

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != 0 {
		t.Errorf("expected no requeue after successful deletion, got %+v", result)
	}
}

func TestHandleDeletion_AppNotFound(t *testing.T) {
	s := newScheme(t)
	now := metav1.Now()
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.DeletionTimestamp = &now

	// App and provider not found in Authentik — should still succeed
	mock := &mockClient{}
	r := newReconciler(s, app, mock)

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != 0 {
		t.Errorf("expected no requeue, got %+v", result)
	}
}

func TestHandleDeletion_DeleteAppError(t *testing.T) {
	s := newScheme(t)
	now := metav1.Now()
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.DeletionTimestamp = &now
	app.Status.ApplicationUID = "uid"

	mock := &mockClient{
		getAppBySlugRes: &authentik.ApplicationInfo{UID: "uid", Slug: "test-app"},
		deleteAppErr:    fmt.Errorf("api error"),
	}
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for delete app failure")
	}
}

// --- Edge case tests ---

func TestReconcile_StaleSecretCleanup(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Name = "new-secret"
	app.Status.SecretName = "old-secret"

	mock := successMock()
	// Build reconciler manually so we can add the old secret to the fake client
	oldSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "old-secret",
			Namespace: "default",
		},
		Data: map[string][]byte{"key": []byte("old-value")},
	}
	if err := controllerutil.SetControllerReference(app, oldSecret, s); err != nil {
		t.Fatalf("failed to set owner: %v", err)
	}
	fakeClient := fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(app, oldSecret).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()

	r := &AuthentikOAuth2ApplicationReconciler{
		Client:         fakeClient,
		Scheme:         s,
		Recorder:       events.NewFakeRecorder(10),
		AuthentikURL:   "http://authentik.test",
		AuthentikToken: "test-token",
		RequeueDelay:   DefaultRequeueDelay,
		NewAuthentikClient: func(string, string) (authentik.Client, error) {
			return mock, nil
		},
	}

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	// Old secret should be deleted
	old := &corev1.Secret{}
	err = r.Get(context.Background(), types.NamespacedName{Name: "old-secret", Namespace: "default"}, old)
	if err == nil {
		t.Error("expected old secret to be deleted")
	}

	// New secret should exist
	newSec := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "new-secret", Namespace: "default"}, newSec); err != nil {
		t.Fatalf("expected new secret to exist: %v", err)
	}

	// Status should reflect new secret name
	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get updated app: %v", err)
	}
	if updated.Status.SecretName != "new-secret" {
		t.Errorf("expected SecretName=%q, got %q", "new-secret", updated.Status.SecretName)
	}
}

func TestReconcile_SecretExternallyDeleted(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	// Status says secret exists, but we don't add it to fake client
	app.Status.SecretName = "test-app-oauth"

	r := newReconciler(s, app, successMock())

	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	// Secret should be recreated
	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("expected secret to be recreated: %v", err)
	}
	if string(secret.Data["client-id"]) != "cid" {
		t.Errorf("expected client-id=%q, got %q", "cid", string(secret.Data["client-id"]))
	}
}

// newReconcilerWithObjects builds a reconciler whose fake client also holds objs.
func newReconcilerWithObjects(s *runtime.Scheme, app *authentikv1alpha1.AuthentikOAuth2Application, mock *mockClient, objs ...runtime.Object) *AuthentikOAuth2ApplicationReconciler {
	r := newReconciler(s, app, mock)
	r.Client = fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(append([]runtime.Object{app}, objs...)...).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()
	return r
}

func TestReconcile_RefusesUnownedExistingSecret(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.UID = "app-uid-1"
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Name = "victim"

	victim := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "victim", Namespace: "default"},
		Type:       corev1.SecretTypeOpaque,
		Data:       map[string][]byte{"db-password": []byte("orig")},
	}
	r := newReconcilerWithObjects(s, app, successMock(), victim)

	if _, err := r.Reconcile(context.Background(), reqFor("test-app", "default")); err == nil {
		t.Fatal("expected error when spec.secret.name targets an unowned secret")
	}

	got := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "victim", Namespace: "default"}, got); err != nil {
		t.Fatalf("expected victim secret to still exist: %v", err)
	}
	if !reflect.DeepEqual(got.Data, map[string][]byte{"db-password": []byte("orig")}) {
		t.Errorf("expected victim data unchanged, got %v", got.Data)
	}
	if len(got.OwnerReferences) != 0 {
		t.Errorf("expected no owner references on victim, got %v", got.OwnerReferences)
	}
	if _, ok := got.Labels["app.kubernetes.io/managed-by"]; ok {
		t.Errorf("expected no managed-by label on victim, got %v", got.Labels)
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get updated app: %v", err)
	}
	if len(updated.Status.Conditions) == 0 || updated.Status.Conditions[0].Reason != authentikv1alpha1.ReasonSecretError {
		t.Errorf("expected %q condition, got %v", authentikv1alpha1.ReasonSecretError, updated.Status.Conditions)
	}
}

func TestReconcile_UpdatesOwnedExistingSecret(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.UID = "app-uid-1"
	app.Finalizers = []string{FinalizerName}

	owned := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "test-app-oauth", Namespace: "default"},
		Type:       corev1.SecretTypeOpaque,
		Data:       map[string][]byte{"client-id": []byte("stale")},
	}
	if err := controllerutil.SetControllerReference(app, owned, s); err != nil {
		t.Fatalf("failed to set owner: %v", err)
	}
	r := newReconcilerWithObjects(s, app, successMock(), owned)

	if _, err := r.Reconcile(context.Background(), reqFor("test-app", "default")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, got); err != nil {
		t.Fatalf("expected secret to exist: %v", err)
	}
	if string(got.Data["client-id"]) != "cid" {
		t.Errorf("expected client-id=%q, got %q", "cid", string(got.Data["client-id"]))
	}
}

func TestReconcile_StaleSecretNotDeletedWhenUnowned(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.UID = "app-uid-1"
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Name = "new-secret"
	app.Status.SecretName = "victim"

	victim := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "victim", Namespace: "default"},
		Data:       map[string][]byte{"db-password": []byte("orig")},
	}
	r := newReconcilerWithObjects(s, app, successMock(), victim)

	if _, err := r.Reconcile(context.Background(), reqFor("test-app", "default")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "victim", Namespace: "default"}, got); err != nil {
		t.Fatalf("expected unowned stale secret to survive: %v", err)
	}
}

func TestReconcile_GenerationSkip_NoEventOnDriftCheck(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Generation = 2
	app.Status.ObservedGeneration = 2

	recorder := events.NewFakeRecorder(10)
	mock := successMock()
	fakeClient := fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(app).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()

	r := &AuthentikOAuth2ApplicationReconciler{
		Client:         fakeClient,
		Scheme:         s,
		Recorder:       recorder,
		AuthentikURL:   "http://authentik.test",
		AuthentikToken: "test-token",
		RequeueDelay:   DefaultRequeueDelay,
		NewAuthentikClient: func(string, string) (authentik.Client, error) {
			return mock, nil
		},
	}

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// No "Synced" event should be emitted since generation didn't change
	select {
	case evt := <-recorder.Events:
		t.Errorf("expected no Synced event on drift check, got: %s", evt)
	default:
		// Expected: no events
	}
}

func TestReconcile_GenerationChanged_EmitsSyncedEvent(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Generation = 2
	app.Status.ObservedGeneration = 1

	recorder := events.NewFakeRecorder(10)
	mock := successMock()
	fakeClient := fake.NewClientBuilder().
		WithScheme(s).
		WithRuntimeObjects(app).
		WithStatusSubresource(&authentikv1alpha1.AuthentikOAuth2Application{}).
		Build()

	r := &AuthentikOAuth2ApplicationReconciler{
		Client:         fakeClient,
		Scheme:         s,
		Recorder:       recorder,
		AuthentikURL:   "http://authentik.test",
		AuthentikToken: "test-token",
		RequeueDelay:   DefaultRequeueDelay,
		NewAuthentikClient: func(string, string) (authentik.Client, error) {
			return mock, nil
		},
	}

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have a "Synced" event
	select {
	case evt := <-recorder.Events:
		if evt == "" {
			t.Error("expected non-empty Synced event")
		}
	default:
		t.Error("expected Synced event when generation changed, got none")
	}
}

func TestReconcile_ProviderExistsButAppDoesNot(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	app.Status.ProviderID = 5

	mock := successMock()
	// Provider already exists, app does not
	mock.getProviderByIDRes = &authentik.ProviderInfo{ID: 5, Name: "test-app-provider", ClientID: "cid", ClientSecret: "csec"}
	mock.updateProviderRes = &authentik.ProviderInfo{ID: 5, Name: "test-app-provider", ClientID: "cid", ClientSecret: "csec"}
	// getAppBySlugRes is nil (not found) — createAppRes is already set by successMock

	r := newReconciler(s, app, mock)
	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}
	if updated.Status.ProviderID != 5 {
		t.Errorf("expected ProviderID=5, got %d", updated.Status.ProviderID)
	}
	if updated.Status.ApplicationUID != "app-uid" {
		t.Errorf("expected ApplicationUID=%q, got %q", "app-uid", updated.Status.ApplicationUID)
	}
}

func TestReconcile_AppExistsButProviderDoesNot(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	// Provider does not exist — createProviderRes is already set by successMock
	mock.getProviderByNameRes = nil
	// App already exists and this resource owns it
	app.Status.ApplicationUID = "existing-uid"
	mock.getAppBySlugRes = &authentik.ApplicationInfo{UID: "existing-uid", Slug: "test-app", Name: "Test App"}
	mock.updateAppRes = &authentik.ApplicationInfo{UID: "updated-uid", Slug: "test-app", Name: "Test App"}

	r := newReconciler(s, app, mock)
	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}
	// Provider was newly created
	if updated.Status.ProviderID != 1 {
		t.Errorf("expected ProviderID=1, got %d", updated.Status.ProviderID)
	}
	// App was updated (not created)
	if updated.Status.ApplicationUID != "updated-uid" {
		t.Errorf("expected ApplicationUID=%q, got %q", "updated-uid", updated.Status.ApplicationUID)
	}
}

func TestReconcile_ProviderURLsPartialData(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderURLsRes = &authentik.ProviderURLs{
		Issuer:    "https://auth/issuer",
		Authorize: "https://auth/authorize",
		Token:     "https://auth/token",
		// UserInfo, Logout, JWKS, ProviderInfo left empty
	}

	r := newReconciler(s, app, mock)
	result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter != DefaultRequeueDelay {
		t.Errorf("expected RequeueAfter=%v, got %v", DefaultRequeueDelay, result.RequeueAfter)
	}

	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("expected secret to exist: %v", err)
	}
	if string(secret.Data["issuer-url"]) != "https://auth/issuer" {
		t.Errorf("expected issuer-url=%q, got %q", "https://auth/issuer", string(secret.Data["issuer-url"]))
	}
}

func TestHandleDeletion_AppDeleteSucceedsProviderDeleteFails(t *testing.T) {
	s := newScheme(t)
	now := metav1.Now()
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.DeletionTimestamp = &now
	app.Status.ProviderID = 42

	mock := &mockClient{
		getAppBySlugRes:    &authentik.ApplicationInfo{UID: "uid", Slug: "test-app"},
		getProviderByIDRes: &authentik.ProviderInfo{ID: 42},
		deleteProviderErr:  fmt.Errorf("provider API timeout"),
	}
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for provider delete failure")
	}

	// Finalizer should still be present
	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}
	found := false
	for _, f := range updated.Finalizers {
		if f == FinalizerName {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected finalizer to still be present after partial deletion failure")
	}
}

func TestHandleDeletion_ProviderCheckFails(t *testing.T) {
	s := newScheme(t)
	now := metav1.Now()
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.DeletionTimestamp = &now
	app.Status.ProviderID = 42

	mock := &mockClient{
		// App deletion succeeds (app not found)
		getProviderByIDErr: fmt.Errorf("network error"),
	}
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for provider check failure")
	}
}

func TestReconcile_CustomSecretLabelsAndAnnotations(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Labels = map[string]string{"team": "platform"}
	app.Spec.Secret.Annotations = map[string]string{"note": "managed"}

	r := newReconciler(s, app, successMock())
	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("expected secret to exist: %v", err)
	}

	// Check custom label
	if secret.Labels["team"] != "platform" {
		t.Errorf("expected label team=platform, got %q", secret.Labels["team"])
	}
	// Check managed-by label
	if secret.Labels["app.kubernetes.io/managed-by"] != "authentik-operator" {
		t.Errorf("expected managed-by label, got %q", secret.Labels["app.kubernetes.io/managed-by"])
	}
	// Check application label
	if secret.Labels["goauthentik.io/application"] != "test-app" {
		t.Errorf("expected application label, got %q", secret.Labels["goauthentik.io/application"])
	}
	// Check custom annotation
	if secret.Annotations["note"] != "managed" {
		t.Errorf("expected annotation note=managed, got %q", secret.Annotations["note"])
	}
}

func TestReconcile_CustomTemplate(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.Secret.Template = "my-id: {{ .ClientID }}\nmy-secret: {{ .ClientSecret }}"

	r := newReconciler(s, app, successMock())
	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("expected secret to exist: %v", err)
	}

	if string(secret.Data["my-id"]) != "cid" {
		t.Errorf("expected my-id=%q, got %q", "cid", string(secret.Data["my-id"]))
	}
	if string(secret.Data["my-secret"]) != "csec" {
		t.Errorf("expected my-secret=%q, got %q", "csec", string(secret.Data["my-secret"]))
	}
	// Default keys should not be present
	if _, ok := secret.Data["client-id"]; ok {
		t.Error("expected default key 'client-id' to not be present with custom template")
	}
}

func TestReconcile_SecretDataUnchanged_SkipsUpdate(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	mock := successMock()

	r := newReconciler(s, app, mock)

	// First reconcile — creates the secret
	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("first reconcile unexpected error: %v", err)
	}

	// Second reconcile — secret data should be unchanged, skips update
	_, err = r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err != nil {
		t.Fatalf("second reconcile unexpected error: %v", err)
	}

	// Secret should still exist with correct data
	secret := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: "test-app-oauth", Namespace: "default"}, secret); err != nil {
		t.Fatalf("expected secret to still exist: %v", err)
	}
	if string(secret.Data["client-id"]) != "cid" {
		t.Errorf("expected client-id=%q, got %q", "cid", string(secret.Data["client-id"]))
	}
}

func TestReconcile_StatusCondition_OnProviderError(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderByNameErr = fmt.Errorf("api timeout")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error")
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}

	if len(updated.Status.Conditions) == 0 {
		t.Fatal("expected at least one condition")
	}
	cond := updated.Status.Conditions[0]
	if cond.Type != authentikv1alpha1.ConditionTypeReady {
		t.Errorf("expected condition type=%q, got %q", authentikv1alpha1.ConditionTypeReady, cond.Type)
	}
	if cond.Status != metav1.ConditionFalse {
		t.Errorf("expected condition status=False, got %s", cond.Status)
	}
	if cond.Reason != authentikv1alpha1.ReasonAuthentikError {
		t.Errorf("expected reason=%q, got %q", authentikv1alpha1.ReasonAuthentikError, cond.Reason)
	}
}

func TestReconcile_StatusCondition_OnSecretError(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderURLsErr = fmt.Errorf("urls unavailable")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error")
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}

	if len(updated.Status.Conditions) == 0 {
		t.Fatal("expected at least one condition")
	}
	cond := updated.Status.Conditions[0]
	if cond.Reason != authentikv1alpha1.ReasonSecretError {
		t.Errorf("expected reason=%q, got %q", authentikv1alpha1.ReasonSecretError, cond.Reason)
	}
}

func TestReconcile_UpdateProviderFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}

	mock := successMock()
	mock.getProviderByNameRes = &authentik.ProviderInfo{ID: 5, Name: "test-app-provider"}
	mock.updateProviderErr = fmt.Errorf("update denied")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil {
		t.Fatal("expected error for update provider failure")
	}

	updated := &authentikv1alpha1.AuthentikOAuth2Application{}
	if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
		t.Fatalf("failed to get app: %v", err)
	}
	if len(updated.Status.Conditions) == 0 {
		t.Fatal("expected at least one condition")
	}
	if updated.Status.Conditions[0].Reason != authentikv1alpha1.ReasonAuthentikError {
		t.Errorf("expected reason=%q, got %q", authentikv1alpha1.ReasonAuthentikError, updated.Status.Conditions[0].Reason)
	}
}

func TestSecretDataEqual(t *testing.T) {
	tests := []struct {
		name string
		a    map[string][]byte
		b    map[string][]byte
		want bool
	}{
		{
			name: "identical maps",
			a:    map[string][]byte{"key": []byte("val")},
			b:    map[string][]byte{"key": []byte("val")},
			want: true,
		},
		{
			name: "different values",
			a:    map[string][]byte{"key": []byte("val1")},
			b:    map[string][]byte{"key": []byte("val2")},
			want: false,
		},
		{
			name: "extra key in a",
			a:    map[string][]byte{"k1": []byte("v"), "k2": []byte("v")},
			b:    map[string][]byte{"k1": []byte("v")},
			want: false,
		},
		{
			name: "extra key in b",
			a:    map[string][]byte{"k1": []byte("v")},
			b:    map[string][]byte{"k1": []byte("v"), "k2": []byte("v")},
			want: false,
		},
		{
			name: "both empty",
			a:    map[string][]byte{},
			b:    map[string][]byte{},
			want: true,
		},
		{
			name: "nil vs empty",
			a:    nil,
			b:    map[string][]byte{},
			want: true,
		},
		{
			name: "both nil",
			a:    nil,
			b:    nil,
			want: true,
		},
		{
			name: "same content different backing arrays",
			a:    map[string][]byte{"key": append([]byte(nil), "value"...)},
			b:    map[string][]byte{"key": []byte("value")},
			want: true,
		},
		{
			name: "multiple keys all equal",
			a:    map[string][]byte{"a": []byte("1"), "b": []byte("2"), "c": []byte("3")},
			b:    map[string][]byte{"a": []byte("1"), "b": []byte("2"), "c": []byte("3")},
			want: true,
		},
		{
			name: "multiple keys one differs",
			a:    map[string][]byte{"a": []byte("1"), "b": []byte("2"), "c": []byte("3")},
			b:    map[string][]byte{"a": []byte("1"), "b": []byte("X"), "c": []byte("3")},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := secretDataEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("secretDataEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReconcile_GroupBindingsSynced(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.GroupBindings = []string{"Users", "Admins"}
	mock := successMock()
	r := newReconciler(s, app, mock)

	if _, err := r.Reconcile(context.Background(), reqFor("test-app", "default")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.syncBindingsCalls) != 1 || !reflect.DeepEqual(mock.syncBindingsCalls[0], []string{"Users", "Admins"}) {
		t.Errorf("expected one sync with [Users Admins], got %v", mock.syncBindingsCalls)
	}
}

func TestReconcile_NoGroupBindingsSkipsSync(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	mock := successMock()
	r := newReconciler(s, app, mock)

	if _, err := r.Reconcile(context.Background(), reqFor("test-app", "default")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.syncBindingsCalls) != 0 {
		t.Errorf("expected no binding sync, got %v", mock.syncBindingsCalls)
	}
}

func TestReconcile_GroupBindingsFailure(t *testing.T) {
	s := newScheme(t)
	app := newApp("test-app", "default")
	app.Finalizers = []string{FinalizerName}
	app.Spec.GroupBindings = []string{"Missing"}
	mock := successMock()
	mock.syncBindingsErr = fmt.Errorf("group \"Missing\" not found in authentik")
	r := newReconciler(s, app, mock)

	_, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
	if err == nil || !strings.Contains(err.Error(), "failed to sync group bindings") {
		t.Fatalf("expected group binding error, got %v", err)
	}
}

func TestReconcile_SigningKeyAllowList(t *testing.T) {
	tests := []struct {
		name    string
		allowed []string
		key     string
		wantOK  bool
	}{
		{"empty allow-list accepts any key", nil, "team-a-kp", true},
		{"listed key accepted", []string{"shared-kp", "team-b-kp"}, "team-b-kp", true},
		{"unlisted key rejected", []string{"shared-kp", "team-b-kp"}, "team-a-kp", false},
		{"no key accepted with allow-list", []string{"shared-kp"}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newScheme(t)
			app := newApp("test-app", "default")
			app.Finalizers = []string{FinalizerName}
			app.Spec.Provider.SigningKey = tt.key

			r := newReconciler(s, app, successMock())
			r.AllowedSigningKeypairs = tt.allowed

			result, err := r.Reconcile(context.Background(), reqFor("test-app", "default"))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			updated := &authentikv1alpha1.AuthentikOAuth2Application{}
			if err := r.Get(context.Background(), reqFor("test-app", "default").NamespacedName, updated); err != nil {
				t.Fatalf("failed to get app: %v", err)
			}
			if tt.wantOK {
				if updated.Status.ProviderID != 1 {
					t.Errorf("expected ProviderID=1, got %d", updated.Status.ProviderID)
				}
				return
			}
			if result.RequeueAfter != 0 {
				t.Errorf("expected no requeue for rejected key, got %+v", result)
			}
			if updated.Status.ProviderID != 0 {
				t.Errorf("expected no provider for rejected key, got ProviderID=%d", updated.Status.ProviderID)
			}
			if len(updated.Status.Conditions) == 0 {
				t.Fatal("expected at least one condition")
			}
			if updated.Status.Conditions[0].Reason != authentikv1alpha1.ReasonValidationFailed {
				t.Errorf("expected reason=%q, got %q", authentikv1alpha1.ReasonValidationFailed, updated.Status.Conditions[0].Reason)
			}
		})
	}
}
