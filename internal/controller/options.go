package controller

import (
	"time"

	"k8s.io/client-go/util/workqueue"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	minRetryDelay = time.Second
	maxRetryDelay = 10 * time.Minute
)

// Options returns the options that all controllers use. A failed reconcile is
// retried after 1 second. The delay doubles with each failure, up to 10 minutes.
func Options() ctrlcontroller.Options {
	return ctrlcontroller.Options{
		MaxConcurrentReconciles: 2,
		RateLimiter:             workqueue.NewTypedItemExponentialFailureRateLimiter[reconcile.Request](minRetryDelay, maxRetryDelay),
	}
}

// ResourcePredicate ignores updates that do not change the spec. The operator
// writes the status itself, so these updates would bypass the retry delay.
var ResourcePredicate predicate.Predicate = predicate.GenerationChangedPredicate{}
