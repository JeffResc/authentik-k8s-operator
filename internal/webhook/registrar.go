package webhook

import (
	"context"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	registerTimeout       = 30 * time.Second
	registerRetryInterval = 30 * time.Second
)

// Registrar registers the event webhook in Authentik and tries again until it
// succeeds. It does not remove the registration on shutdown: in a rolling
// update, the old pod would remove what the new pod registered. The Helm
// pre-delete hook removes it when the operator is uninstalled.
type Registrar struct {
	Register func(ctx context.Context) error
}

// Start implements manager.Runnable.
func (r *Registrar) Start(ctx context.Context) error {
	logger := log.FromContext(ctx).WithName("event-webhook-registrar")
	for {
		err := r.registerOnce(ctx)
		if err == nil {
			logger.Info("event webhook registered in Authentik")
			return nil
		}
		logger.Error(err, "failed to register event webhook in Authentik, using polling-only drift detection until it succeeds")

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(registerRetryInterval):
		}
	}
}

func (r *Registrar) registerOnce(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, registerTimeout)
	defer cancel()
	return r.Register(ctx)
}
