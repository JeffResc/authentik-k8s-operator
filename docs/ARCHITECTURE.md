# Architecture

## Component Overview

```
┌──────────────────────────────────────────────────┐
│                  Kubernetes                       │
│                                                   │
│  AuthentikOAuth2Application CR ──► Controller ──► Secret│
│                                   │               │
└───────────────────────────────────┼───────────────┘
                                    │
                                    ▼
                            ┌──────────────┐
                            │  Authentik    │
                            │  API (v3)    │
                            └──────────────┘
```

The operator watches `AuthentikOAuth2Application` custom resources and reconciles them against both the Authentik API and the Kubernetes API.

## Reconciliation Loop

Each reconciliation cycle follows this sequence:

1. **Fetch CR** — Read the `AuthentikOAuth2Application` from the Kubernetes API
2. **Check deletion** — If the CR is being deleted, run finalizer cleanup
3. **Add finalizer** — Ensure the finalizer is present for cleanup on delete
4. **Validate template** — Parse the secret template (if custom); reject with a condition if invalid
5. **Reconcile provider** — Update the provider found by `status.providerId`. Otherwise create it. A provider with the same name that this CR did not create is an error
6. **Reconcile application** — Update the application if its UID matches `status.applicationUid`. Otherwise create it. An application with the same slug and another UID is an error
7. **Reconcile secret** — Fetch OIDC URLs, render the template, create or update the Kubernetes secret
8. **Update status** — Set the Ready condition and populate status fields

## Group Reconciliation

The `AuthentikGroup` controller syncs one Authentik group per CR. It has no secret.

1. **Check privileged fields** — Reject `isSuperuser`, `parents` and `roles` unless `--allow-group-privileged-fields` is set
2. **Find group** — Look up by `status.groupUid`. If not set or not found, look up by name. The group must carry the attribute `goauthentik.io/owner: <namespace>/<name>`. A group without this owner value is never adopted or changed.
3. **Resolve references** — Resolve `parents` (group names) and `roles` (role names) to UUIDs
4. **Create or update** — Write the owner attribute. Updates use PATCH and do not send `users`, so membership is never changed
5. **Delete** — The finalizer `goauthentik.io/group-finalizer` deletes the group only if it carries the owner value and no binding uses it, unless `deletionPolicy: Retain`

## Finalizer Lifecycle

1. **Add**: On first reconcile, the finalizer `goauthentik.io/finalizer` is added to the CR
2. **Cleanup**: When the CR is deleted, the finalizer triggers deletion of the Authentik application and provider
3. **Remove**: After cleanup succeeds, the finalizer is removed, allowing Kubernetes to complete deletion

The Kubernetes secret is cleaned up automatically via owner references (garbage collection).

## Secret Template Rendering

1. The controller collects OAuth2 credentials (client ID/secret) and OIDC endpoint URLs from Authentik
2. These are passed to a Go template (either the default or a user-provided one). One execution has limits on its time, its output, and the total size of its function results
3. The template output is parsed as `key: value` lines. The number of nodes, the number of keys, and the total size of the values are checked before the values are copied
4. The resulting map becomes the secret's `data` field

## Requeue Strategy

- **Periodic**: Every 5 minutes for drift detection (ensures Authentik stays in sync)
- **Backoff on error**: A failed reconcile is retried after 1 second. The delay doubles with each failure, up to 10 minutes
- **No requeue on user error**: Invalid templates don't requeue — the user must fix the CR
- **Spec changes only**: An update of only the status or the metadata of a CR does not trigger a reconcile. Otherwise, the status that the operator writes would bypass the backoff

## Failure Safety

- **Creation**: The operator creates a provider or an application under the temporary name `creating_<CR UID>` and records its ID in the status. Then it sets the final name. After a crash, the temporary name identifies the object, so the operator can continue or delete it. If two operators create the same object at the same time, the one that cannot record its ID deletes its duplicate
- **Group bindings**: Authentik opens an application without bindings to every user. A new application gets its provider only after its bindings exist. For a change, the operator creates new bindings before it deletes old ones. If it cannot sync the bindings and no active binding remains, it detaches the provider. It does not delete a group that a binding still uses
- **Secret rename**: The operator deletes the old secret only after the new one exists
- **API client**: All controllers share one client, which limits requests to 10 per second. An attempt times out after 30 seconds. A 404 response that does not come from Authentik, or an empty success response, is an error. The client does not follow a redirect, unless it upgrades the same request to HTTPS. An error contains the response body only if Authentik reported the error
- **Readiness**: A background check polls Authentik every 10 seconds. The probe reports its result, and tolerates an outage for `--readiness-grace-period`
- **Event webhook**: The leader registers the webhook in Authentik and tries again until it succeeds. The registration stays when a pod stops. The Helm pre-delete hook removes it. If you disable the feature without an uninstall, run the operator with `--cleanup-event-webhooks`

## Key Packages

| Package | Purpose |
|---------|---------|
| `cmd/` | Entry point, manager setup, readiness probe |
| `api/v1alpha1/` | CRD type definitions |
| `internal/controller/` | Reconciliation logic |
| `internal/authentik/` | Authentik API client (providers, applications, health) |
| `internal/template/` | Secret template rendering |
