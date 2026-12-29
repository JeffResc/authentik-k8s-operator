package authentik

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	api "goauthentik.io/api/v3"
)

// httpErrorStatus matches SDK errors that start with an HTTP error status, for example "404 Not Found".
var httpErrorStatus = regexp.MustCompile(`^[45]\d\d\b`)

// withBody adds the response body to an API error only if the server reported an
// error. The body of any other response can contain credentials, and this error
// goes to the status of a custom resource, where its author can read it.
func withBody(operation, message, body string) error {
	if !httpErrorStatus.MatchString(message) {
		return fmt.Errorf("%s: %s (response body not shown)", operation, message)
	}
	return fmt.Errorf("%s: %s - %s", operation, message, body)
}

// extractAPIError extracts detailed error information from Authentik API errors
func extractAPIError(err error, operation string) error {
	// Try to extract GenericOpenAPIError which contains the response body
	var apiErrPtr *api.GenericOpenAPIError
	if errors.As(err, &apiErrPtr) && apiErrPtr != nil {
		// Try body first
		body := string(apiErrPtr.Body())
		if body != "" {
			return withBody(operation, apiErrPtr.Error(), body)
		}
		// Try model (SDK decodes ValidationError for 400s)
		if model := apiErrPtr.Model(); model != nil {
			return fmt.Errorf("%s: %s - %+v", operation, apiErrPtr.Error(), model)
		}
		return fmt.Errorf("%s: %s", operation, apiErrPtr.Error())
	}

	// Check if error implements the Body() method directly (interface check)
	type bodyError interface {
		Body() []byte
		Error() string
	}
	var be bodyError
	if errors.As(err, &be) {
		body := string(be.Body())
		if body != "" {
			return withBody(operation, be.Error(), body)
		}
	}

	return fmt.Errorf("%s: %w", operation, err)
}

// Client defines the interface for interacting with the Authentik API.
// This enables mock implementations for testing.
type Client interface {
	HealthCheck(ctx context.Context) error
	GetOAuth2ProviderByName(ctx context.Context, name string) (*ProviderInfo, error)
	GetOAuth2ProviderByID(ctx context.Context, id int32) (*ProviderInfo, error)
	CreateOAuth2Provider(ctx context.Context, name string, opts *OAuth2ProviderOptions) (*ProviderInfo, error)
	UpdateOAuth2Provider(ctx context.Context, id int32, name string, opts *OAuth2ProviderOptions) (*ProviderInfo, error)
	DeleteOAuth2Provider(ctx context.Context, id int32) error
	GetOAuth2ProviderURLs(ctx context.Context, providerID int32) (*ProviderURLs, error)
	GetSAMLProviderByName(ctx context.Context, name string) (*SAMLProviderInfo, error)
	GetSAMLProviderByID(ctx context.Context, id int32) (*SAMLProviderInfo, error)
	CreateSAMLProvider(ctx context.Context, name string, opts *SAMLProviderOptions) (*SAMLProviderInfo, error)
	UpdateSAMLProvider(ctx context.Context, id int32, name string, opts *SAMLProviderOptions) (*SAMLProviderInfo, error)
	DeleteSAMLProvider(ctx context.Context, id int32) error
	GetSAMLProviderMetadata(ctx context.Context, providerID int32) (string, error)
	GetApplicationBySlug(ctx context.Context, slug string) (*ApplicationInfo, error)
	CreateApplication(ctx context.Context, slug, name string, providerID int32, opts *ApplicationOptions) (*ApplicationInfo, error)
	UpdateApplication(ctx context.Context, currentSlug, slug, name string, providerID int32, opts *ApplicationOptions) (*ApplicationInfo, error)
	DetachProvider(ctx context.Context, slug string) error
	DeleteApplication(ctx context.Context, slug string) error
	SyncGroupBindings(ctx context.Context, appUID string, groupNames []string) error
	HasActiveBindings(ctx context.Context, appUID string) (bool, error)
	GetGroupByUID(ctx context.Context, uid string) (*GroupInfo, error)
	GetGroupByName(ctx context.Context, name string) (*GroupInfo, error)
	CreateGroup(ctx context.Context, opts *GroupOptions) (*GroupInfo, error)
	UpdateGroup(ctx context.Context, uid string, opts *GroupOptions) (*GroupInfo, error)
	IsGroupBound(ctx context.Context, uid string) (bool, error)
	DeleteGroup(ctx context.Context, uid string) error
}

// Verify APIClient implements Client at compile time.
var _ Client = (*APIClient)(nil)

// APIClient wraps the Authentik API client
type APIClient struct {
	api     *api.APIClient
	baseURL string
}

// requestTimeout limits one HTTP attempt, so a hung Authentik cannot block a worker forever.
const requestTimeout = 30 * time.Second

// cappedBackoff limits the delay between attempts to maxDelay, also when the
// server requests a longer one with a Retry-After header.
func cappedBackoff(minDelay, maxDelay time.Duration, attempt int, resp *http.Response) time.Duration {
	return min(retryablehttp.DefaultBackoff(minDelay, maxDelay, attempt, resp), maxDelay)
}

// checkRedirect follows a redirect only if it upgrades the same request to HTTPS.
// Any other redirect would send the API token to an endpoint that the operator
// did not request. The client then returns the redirect response as an error.
func checkRedirect(req *http.Request, via []*http.Request) error {
	original := via[0].URL
	if req.URL.Scheme != "https" || req.URL.Hostname() != original.Hostname() || req.URL.RequestURI() != original.RequestURI() {
		return http.ErrUseLastResponse
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	return nil
}

// NewClient creates a new Authentik API client with automatic retry on transient errors.
// The rate limit applies to one client, so share the client between reconciles.
func NewClient(baseURL, token string) (*APIClient, error) {
	// Ensure URL doesn't have trailing slash
	baseURL = strings.TrimSuffix(baseURL, "/")

	cfg := api.NewConfiguration()
	cfg.Host = strings.TrimPrefix(strings.TrimPrefix(baseURL, "https://"), "http://")
	cfg.Scheme = "https"
	if strings.HasPrefix(baseURL, "http://") {
		cfg.Scheme = "http"
	}

	// Add bearer token authentication
	cfg.AddDefaultHeader("Authorization", fmt.Sprintf("Bearer %s", token))

	// Configure retryable HTTP client for transient error resilience,
	// wrapping the instrumented transport for Prometheus metrics.
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 3
	retryClient.Logger = slog.Default()
	retryClient.Backoff = cappedBackoff
	retryClient.HTTPClient.Timeout = requestTimeout
	retryClient.HTTPClient.CheckRedirect = checkRedirect
	retryClient.HTTPClient.Transport = &validatingTransport{
		next: &instrumentedTransport{
			next: newRateLimitedTransport(http.DefaultTransport, 10, 20),
		},
	}
	cfg.HTTPClient = retryClient.StandardClient()
	// The outer client also follows redirects that the inner client returns.
	cfg.HTTPClient.CheckRedirect = checkRedirect

	client := api.NewAPIClient(cfg)

	return &APIClient{
		api:     client,
		baseURL: baseURL,
	}, nil
}

// GetBaseURL returns the base URL of the Authentik instance
func (c *APIClient) GetBaseURL() string {
	return c.baseURL
}

// CoreAPI returns the Core API client
func (c *APIClient) CoreAPI() *api.CoreAPIService {
	return c.api.CoreAPI
}

// ProvidersAPI returns the Providers API client
func (c *APIClient) ProvidersAPI() *api.ProvidersAPIService {
	return c.api.ProvidersAPI
}

// FlowsAPI returns the Flows API client
func (c *APIClient) FlowsAPI() *api.FlowsAPIService {
	return c.api.FlowsAPI
}

// HealthCheck performs a basic health check against the Authentik API
func (c *APIClient) HealthCheck(ctx context.Context) error {
	_, resp, err := c.api.CoreAPI.CoreBrandsCurrentRetrieve(ctx).Execute()
	if err != nil {
		return extractAPIError(err, "health check failed")
	}
	if resp == nil {
		return fmt.Errorf("health check failed: nil response")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}
	return nil
}

// flowSlugPattern matches a valid Authentik slug.
var flowSlugPattern = regexp.MustCompile(`^[-a-zA-Z0-9_]+$`)

// getFlowPK returns the primary key of the flow with this slug. kind names the
// flow in errors. The slug comes from a custom resource and becomes a path
// segment of a request with the API token, so any other value is rejected first.
func (c *APIClient) getFlowPK(ctx context.Context, kind, slug string) (string, error) {
	if !flowSlugPattern.MatchString(slug) {
		return "", fmt.Errorf("%s flow %q is not a valid slug: use only letters, digits, hyphens and underscores", kind, slug)
	}
	flow, resp, err := c.api.FlowsAPI.FlowsInstancesRetrieve(ctx, slug).Execute()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return "", fmt.Errorf("%s flow %q not found", kind, slug)
		}
		return "", extractAPIError(err, fmt.Sprintf("failed to get %s flow", kind))
	}
	return flow.Pk, nil
}

// GetCertificateByName looks up a certificate/keypair by name and returns its UUID
func (c *APIClient) GetCertificateByName(ctx context.Context, name string) (string, error) {
	certs, resp, err := c.api.CryptoAPI.CryptoCertificatekeypairsList(ctx).Name(name).PageSize(1).Execute()
	if err != nil {
		return "", extractAPIError(err, "failed to list certificates")
	}
	if resp != nil && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to list certificates: status %d", resp.StatusCode)
	}

	if len(certs.Results) == 0 {
		return "", fmt.Errorf("certificate %q not found", name)
	}

	// Return the first matching certificate's UUID
	return certs.Results[0].Pk, nil
}

// GetSAMLPropertyMappingByName looks up a SAML property mapping by name and returns its UUID.
func (c *APIClient) GetSAMLPropertyMappingByName(ctx context.Context, name string) (string, error) {
	mappings, resp, err := c.api.PropertymappingsAPI.PropertymappingsProviderSamlList(ctx).Name(name).PageSize(1).Execute()
	if err != nil {
		return "", extractAPIError(err, "failed to list SAML property mappings")
	}
	if resp != nil && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to list SAML property mappings: status %d", resp.StatusCode)
	}

	if len(mappings.Results) == 0 {
		return "", fmt.Errorf("SAML property mapping %q not found", name)
	}

	return mappings.Results[0].Pk, nil
}

// GetScopeMappingByName looks up a scope mapping by its scope name (e.g., "openid", "email", "profile")
func (c *APIClient) GetScopeMappingByName(ctx context.Context, scopeName string) (string, error) {
	mappings, resp, err := c.api.PropertymappingsAPI.PropertymappingsProviderScopeList(ctx).ScopeName(scopeName).PageSize(1).Execute()
	if err != nil {
		return "", extractAPIError(err, "failed to list scope mappings")
	}
	if resp != nil && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to list scope mappings: status %d", resp.StatusCode)
	}

	if len(mappings.Results) == 0 {
		return "", fmt.Errorf("scope mapping for %q not found", scopeName)
	}

	// Return the first matching scope mapping's UUID
	return mappings.Results[0].Pk, nil
}
