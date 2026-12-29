package controller

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/JeffResc/authentik-k8s-operator/internal/authentik"
)

// temporaryName returns the name under which owner creates an object in
// Authentik. The object gets its final name after its ID is recorded in the
// status. If the operator stops before that, the temporary name proves that
// owner created the object. No other resource can claim it: the UID is unique,
// and a slug cannot contain an underscore.
func temporaryName(owner client.Object) string {
	return "creating_" + string(owner.GetUID())
}

// discardDuplicate handles recordErr, a failure to record a created object in
// the status of owner. If another operator recorded a different object at the
// same time, nothing refers to the created one, so discardDuplicate deletes it.
// In all other cases it keeps the object: the next reconcile, or the deletion of
// owner, finds it by its temporary name. It reads the current state of owner into
// latest and not into owner, so the caller cannot overwrite the other status.
func discardDuplicate(ctx context.Context, c client.Client, owner, latest client.Object, recordErr error, isDuplicate func() bool, deleteObject func() error) error {
	if !apierrors.IsConflict(recordErr) {
		return recordErr
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(owner), latest); err != nil {
		return errors.Join(recordErr, err)
	}
	if latest.GetUID() != owner.GetUID() || !isDuplicate() {
		return recordErr
	}
	return errors.Join(recordErr, deleteObject())
}

// ensureApplication creates or updates the Authentik application of owner.
// ownedUID is the UID recorded in the status, and recordUID records a new one.
//
// Authentik opens an application without bindings to every user. A new
// application therefore gets its provider only after its group bindings exist.
func ensureApplication(ctx context.Context, akClient authentik.Client, owner client.Object, slug, name string, providerID int32, ownedUID string, opts *authentik.ApplicationOptions, recordUID func(uid string) error) (*authentik.ApplicationInfo, error) {
	logger := log.FromContext(ctx)

	currentSlug := slug
	appInfo, err := getOwnedApplication(ctx, akClient, slug, ownedUID)
	if err != nil {
		return nil, err
	}
	if appInfo == nil {
		currentSlug = temporaryName(owner)
		appInfo, err = akClient.GetApplicationBySlug(ctx, currentSlug)
		if err != nil {
			return nil, fmt.Errorf("failed to check for incomplete application: %w", err)
		}
	}
	if appInfo == nil {
		logger.Info("creating new application", "slug", slug)
		appInfo, err = akClient.CreateApplication(ctx, currentSlug, name, 0, nil)
		if err != nil {
			return nil, err
		}
	}
	if appInfo.UID != ownedUID {
		if err := recordUID(appInfo.UID); err != nil {
			return nil, fmt.Errorf("failed to record application UID in status: %w", err)
		}
	}

	if len(opts.GroupBindings) > 0 {
		if err := akClient.SyncGroupBindings(ctx, appInfo.UID, opts.GroupBindings); err != nil {
			return nil, errors.Join(fmt.Errorf("failed to sync group bindings: %w", err), closeUnboundApplication(ctx, akClient, appInfo))
		}
	}

	logger.Info("updating application", "slug", slug)
	return akClient.UpdateApplication(ctx, currentSlug, slug, name, providerID, opts)
}

// closeUnboundApplication detaches the provider from an application that has no
// active binding. Authentik deletes the bindings of a deleted group, which opens
// an application that was bound only to that group. The next successful reconcile
// attaches the provider again.
func closeUnboundApplication(ctx context.Context, akClient authentik.Client, app *authentik.ApplicationInfo) error {
	if !app.HasProvider {
		return nil
	}
	bound, err := akClient.HasActiveBindings(ctx, app.UID)
	if err != nil {
		return fmt.Errorf("failed to check for application bindings: %w", err)
	}
	if bound {
		return nil
	}
	if err := akClient.DetachProvider(ctx, app.Slug); err != nil {
		return err
	}
	log.FromContext(ctx).Info("detached the provider from an application without bindings", "slug", app.Slug)
	return nil
}

// deleteOwnedApplication deletes the Authentik application only when owner owns
// it. It also deletes an incomplete application that a crash left behind.
func deleteOwnedApplication(ctx context.Context, akClient authentik.Client, owner client.Object, slug, ownedUID string) error {
	logger := log.FromContext(ctx)

	existing, err := getOwnedApplication(ctx, akClient, slug, ownedUID)
	if errors.Is(err, errNotOwned) {
		logger.Info("skipping deletion of application not owned by this resource", "slug", slug)
	} else if err != nil {
		return err
	}
	if existing != nil {
		if err := akClient.DeleteApplication(ctx, slug); err != nil {
			return fmt.Errorf("failed to delete application from Authentik: %w", err)
		}
		logger.Info("deleted application from Authentik", "slug", slug)
	}

	incomplete, err := akClient.GetApplicationBySlug(ctx, temporaryName(owner))
	if err != nil {
		return fmt.Errorf("failed to check for incomplete application: %w", err)
	}
	if incomplete == nil {
		return nil
	}
	if err := akClient.DeleteApplication(ctx, temporaryName(owner)); err != nil {
		return fmt.Errorf("failed to delete incomplete application from Authentik: %w", err)
	}
	logger.Info("deleted incomplete application from Authentik", "slug", temporaryName(owner))
	return nil
}

// deleteStaleSecret deletes a secret if the name has changed since the last reconciliation.
// It deletes the old secret only if owner controls it.
func deleteStaleSecret(ctx context.Context, c client.Client, owner client.Object, namespace, oldName, newName string) error {
	if oldName == "" || oldName == newName {
		return nil
	}
	logger := log.FromContext(ctx)
	oldSecret := &corev1.Secret{}
	if err := c.Get(ctx, types.NamespacedName{Name: oldName, Namespace: namespace}, oldSecret); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(oldSecret, owner) {
		logger.Info("not deleting stale secret that is not controlled by this resource", "name", oldName)
		return nil
	}
	if err := c.Delete(ctx, oldSecret); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("failed to delete stale secret %q: %w", oldName, err)
	}
	logger.Info("deleted stale secret after name change", "oldName", oldName, "newName", newName)
	return nil
}

// reconcileSecretObject creates or updates a Kubernetes secret with the given data,
// labels, annotations, and owner reference.
func reconcileSecretObject(ctx context.Context, c client.Client, scheme *runtime.Scheme, owner client.Object, secretName, namespace string, secretData map[string][]byte, specLabels, specAnnotations map[string]string) error {
	logger := log.FromContext(ctx)

	// Check if existing secret already has the correct data
	existing := &corev1.Secret{}
	if err := c.Get(ctx, types.NamespacedName{Name: secretName, Namespace: namespace}, existing); err == nil {
		if !metav1.IsControlledBy(existing, owner) {
			return fmt.Errorf("secret %q already exists and is not controlled by this resource; refusing to modify it", secretName)
		}
		if secretDataEqual(existing.Data, secretData) {
			logger.V(1).Info("secret data unchanged, skipping update", "name", secretName)
			return nil
		}
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, c, secret, func() error {
		if secret.ResourceVersion != "" && !metav1.IsControlledBy(secret, owner) {
			return fmt.Errorf("secret %q already exists and is not controlled by this resource; refusing to modify it", secretName)
		}
		if secret.Labels == nil {
			secret.Labels = make(map[string]string)
		}
		secret.Labels["app.kubernetes.io/managed-by"] = "authentik-operator"
		secret.Labels["goauthentik.io/application"] = owner.GetName()
		for k, v := range specLabels {
			secret.Labels[k] = v
		}

		if secret.Annotations == nil {
			secret.Annotations = make(map[string]string)
		}
		for k, v := range specAnnotations {
			secret.Annotations[k] = v
		}

		secret.Data = secretData
		secret.Type = corev1.SecretTypeOpaque

		return controllerutil.SetControllerReference(owner, secret, scheme)
	})

	if err != nil {
		return fmt.Errorf("failed to create or update secret: %w", err)
	}

	logger.Info("reconciled secret", "name", secretName, "operation", op)
	return nil
}

// secretDataEqual compares two secret data maps for byte-level equality.
func secretDataEqual(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}

// checkSigningKeypairAllowed returns an error if name is set and is not in the
// operator's signing keypair allow-list. An empty allow-list allows any keypair.
func checkSigningKeypairAllowed(allowed []string, name string) error {
	if name == "" || len(allowed) == 0 || slices.Contains(allowed, name) {
		return nil
	}
	return fmt.Errorf("signing keypair %q is not in the operator's allowed signing keypairs", name)
}

// errNotOwned reports that an Authentik object exists but this resource did not create it.
var errNotOwned = errors.New("exists in Authentik but is not owned by this resource")

// getOwnedApplication returns the application with the slug when its UID equals ownedUID.
// It returns nil when no application has the slug, and errNotOwned when another owner has it.
func getOwnedApplication(ctx context.Context, akClient authentik.Client, slug, ownedUID string) (*authentik.ApplicationInfo, error) {
	existing, err := akClient.GetApplicationBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing application: %w", err)
	}
	if existing == nil {
		return nil, nil
	}
	if ownedUID == "" || existing.UID != ownedUID {
		return nil, fmt.Errorf("application %q %w", slug, errNotOwned)
	}
	return existing, nil
}
