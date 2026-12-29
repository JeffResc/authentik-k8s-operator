package authentik

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

const responseMarker = "marker-from-response-body"

func TestProviderRequests_RejectInvalidFlowSlug(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	c := newTestClient(t, server)

	for _, slug := range []string{"a/b", "a.b", "a b", "a?b", "a#b", "a%b", "a\n"} {
		_, err := c.buildProviderRequest(context.Background(), "p", &OAuth2ProviderOptions{
			AuthorizationFlow: slug, InvalidationFlow: "valid", RedirectURIs: []string{"https://example.com/cb"},
		})
		if err == nil || !strings.Contains(err.Error(), "not a valid slug") {
			t.Errorf("OAuth2, slug %q: expected a slug error, got %v", slug, err)
		}
		_, err = c.buildSAMLProviderRequest(context.Background(), 0, "p", &SAMLProviderOptions{
			AuthorizationFlow: slug, InvalidationFlow: "valid", ACSUrl: "https://example.com/acs",
		})
		if err == nil || !strings.Contains(err.Error(), "not a valid slug") {
			t.Errorf("SAML, slug %q: expected a slug error, got %v", slug, err)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("expected no request for an invalid slug, got %d", n)
	}
}

func TestGetFlowPK_ErrorBody(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantBody bool
	}{
		{"success response that does not decode", http.StatusOK, false},
		{"redirect", http.StatusFound, false},
		{"client error", http.StatusConflict, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, `{"unexpected":"`+responseMarker+`"}`)
			}))
			defer server.Close()

			_, err := newTestClient(t, server).getFlowPK(context.Background(), "authorization", "valid_flow-1")
			if err == nil {
				t.Fatal("expected an error")
			}
			if got := strings.Contains(err.Error(), responseMarker); got != tt.wantBody {
				t.Errorf("body in error = %v, want %v: %v", got, tt.wantBody, err)
			}
		})
	}
}

func TestNewClient_DoesNotFollowRedirect(t *testing.T) {
	var followed atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/other" {
			followed.Add(1)
			return
		}
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer server.Close()

	c, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := c.HealthCheck(context.Background()); err == nil {
		t.Error("expected an error for a redirect")
	}
	if n := followed.Load(); n != 0 {
		t.Errorf("expected the redirect not to be followed, got %d requests", n)
	}
}

func TestCheckRedirect(t *testing.T) {
	tests := []struct {
		name, from, to string
		follow         bool
	}{
		{"same request on HTTPS", "http://auth.example.com/api/v3/x/?a=b", "https://auth.example.com/api/v3/x/?a=b", true},
		{"other path", "http://auth.example.com/api/v3/x/", "https://auth.example.com/api/v3/y/", false},
		{"other query", "https://auth.example.com/x?a=b", "https://auth.example.com/x?a=c", false},
		{"other host", "http://auth.example.com/x", "https://other.example.com/x", false},
		{"not HTTPS", "https://auth.example.com/x", "http://auth.example.com/x", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, err := url.Parse(tt.from)
			if err != nil {
				t.Fatal(err)
			}
			to, err := url.Parse(tt.to)
			if err != nil {
				t.Fatal(err)
			}
			err = checkRedirect(&http.Request{URL: to}, []*http.Request{{URL: from}})
			if (err == nil) != tt.follow {
				t.Errorf("follow = %v, want %v (err %v)", err == nil, tt.follow, err)
			}
		})
	}
}
