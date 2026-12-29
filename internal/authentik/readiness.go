package authentik

import (
	"context"
	"net/http"
	"sync"
	"time"
)

const (
	readinessInterval = 10 * time.Second
	readinessTimeout  = 5 * time.Second
)

// ReadinessChecker polls Authentik in the background, so that a readiness probe
// gets an answer at once. Probes have a short timeout, and a health check of an
// unreachable Authentik takes longer than that.
type ReadinessChecker struct {
	client      Client
	gracePeriod time.Duration

	mu          sync.Mutex
	lastHealthy time.Time
	lastErr     error
}

// NewReadinessChecker creates a checker that tolerates an unreachable Authentik
// for gracePeriod.
func NewReadinessChecker(client Client, gracePeriod time.Duration) *ReadinessChecker {
	return &ReadinessChecker{client: client, gracePeriod: gracePeriod, lastHealthy: time.Now()}
}

// Start polls Authentik until ctx is done. It implements manager.Runnable.
func (r *ReadinessChecker) Start(ctx context.Context) error {
	ticker := time.NewTicker(readinessInterval)
	defer ticker.Stop()
	for {
		r.poll(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// NeedLeaderElection implements manager.LeaderElectionRunnable. Every replica
// answers readiness probes, so every replica polls.
func (r *ReadinessChecker) NeedLeaderElection() bool { return false }

func (r *ReadinessChecker) poll(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()
	err := r.client.HealthCheck(ctx)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastErr = err
	if err == nil {
		r.lastHealthy = time.Now()
	}
}

// Check implements healthz.Checker. It fails when Authentik was unreachable for
// longer than the grace period.
func (r *ReadinessChecker) Check(*http.Request) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Since(r.lastHealthy) < r.gracePeriod {
		return nil
	}
	return r.lastErr
}
