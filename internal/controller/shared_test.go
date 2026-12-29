package controller

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/JeffResc/authentik-k8s-operator/internal/authentik"
)

func TestEnsureApplication_BindingSyncFails(t *testing.T) {
	syncErr := errors.New("group not found")
	checkErr := errors.New("cannot list bindings")
	tests := []struct {
		name       string
		hasProv    bool
		bound      bool
		checkErr   error
		wantDetach []string
	}{
		{"no binding remains", true, false, nil, []string{"web"}},
		{"another binding remains", true, true, nil, nil},
		{"no provider attached", false, false, nil, nil},
		{"binding check fails", true, false, checkErr, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockClient{
				getAppBySlugRes:      &authentik.ApplicationInfo{UID: "app-uid", Slug: "web", HasProvider: tt.hasProv},
				syncBindingsErr:      syncErr,
				hasActiveBindingsRes: tt.bound,
				hasActiveBindingsErr: tt.checkErr,
				updateAppErr:         errors.New("unexpected UpdateApplication call"),
			}
			_, err := ensureApplication(context.Background(), mock, newApp("web", "default"), "web", "Web", 1, "app-uid",
				&authentik.ApplicationOptions{GroupBindings: []string{"team"}}, nil)
			if !errors.Is(err, syncErr) || errors.Is(err, mock.updateAppErr) {
				t.Errorf("expected the sync error, got %v", err)
			}
			if tt.checkErr != nil && !errors.Is(err, tt.checkErr) {
				t.Errorf("expected the check error, got %v", err)
			}
			if !slices.Equal(mock.detachProviderCalls, tt.wantDetach) {
				t.Errorf("detached %v, want %v", mock.detachProviderCalls, tt.wantDetach)
			}
		})
	}
}
