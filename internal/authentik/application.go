// Package authentik provides a client for interacting with the Authentik API.
package authentik

import (
	"context"
	"fmt"
	"net/http"

	api "goauthentik.io/api/v3"
)

// ApplicationInfo contains information about an Authentik application
type ApplicationInfo struct {
	UID         string
	Slug        string
	Name        string
	HasProvider bool
}

// GetApplicationBySlug retrieves an application by its slug
func (c *APIClient) GetApplicationBySlug(ctx context.Context, slug string) (*ApplicationInfo, error) {
	app, resp, err := c.api.CoreAPI.CoreApplicationsRetrieve(ctx, slug).Execute()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return nil, nil // Not found is not an error
		}
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	return appInfoFromResponse(app), nil
}

// ApplicationOptions contains optional settings for application creation/update
type ApplicationOptions struct {
	Group            string
	PolicyEngineMode string
	MetaLaunchURL    string
	MetaDescription  string
	MetaPublisher    string
	OpenInNewTab     *bool
	// GroupBindings lists the groups bound to the application.
	// When empty, existing bindings are left unchanged.
	GroupBindings []string
}

// buildApplicationRequest constructs an ApplicationRequest with all shared options.
// A providerID of 0 sets no provider.
func buildApplicationRequest(name, slug string, providerID int32, opts *ApplicationOptions) (*api.ApplicationRequest, error) {
	req := api.NewApplicationRequest(name, slug)
	if providerID != 0 {
		req.SetProvider(providerID)
	}

	if opts != nil {
		if opts.Group != "" {
			req.SetGroup(opts.Group)
		}
		if opts.PolicyEngineMode != "" {
			mode, err := api.NewPolicyEngineModeFromValue(opts.PolicyEngineMode)
			if err != nil {
				return nil, fmt.Errorf("invalid policyEngineMode %q: %w", opts.PolicyEngineMode, err)
			}
			if mode != nil {
				req.SetPolicyEngineMode(*mode)
			}
		}
		if opts.MetaLaunchURL != "" {
			req.SetMetaLaunchUrl(opts.MetaLaunchURL)
		}
		if opts.MetaDescription != "" {
			req.SetMetaDescription(opts.MetaDescription)
		}
		if opts.MetaPublisher != "" {
			req.SetMetaPublisher(opts.MetaPublisher)
		}
		if opts.OpenInNewTab != nil {
			req.SetOpenInNewTab(*opts.OpenInNewTab)
		}
	}

	return req, nil
}

func appInfoFromResponse(app *api.Application) *ApplicationInfo {
	return &ApplicationInfo{
		UID:         app.Pk,
		Slug:        app.Slug,
		Name:        app.Name,
		HasProvider: app.Provider.Get() != nil,
	}
}

// CreateApplication creates a new application in Authentik
func (c *APIClient) CreateApplication(ctx context.Context, slug, name string, providerID int32, opts *ApplicationOptions) (*ApplicationInfo, error) {
	req, err := buildApplicationRequest(name, slug, providerID, opts)
	if err != nil {
		return nil, err
	}

	app, _, err := c.api.CoreAPI.CoreApplicationsCreate(ctx).ApplicationRequest(*req).Execute()
	if err != nil {
		return nil, extractAPIError(err, "failed to create application")
	}

	return appInfoFromResponse(app), nil
}

// UpdateApplication updates the application with currentSlug and sets its slug to slug
func (c *APIClient) UpdateApplication(ctx context.Context, currentSlug, slug, name string, providerID int32, opts *ApplicationOptions) (*ApplicationInfo, error) {
	req, err := buildApplicationRequest(name, slug, providerID, opts)
	if err != nil {
		return nil, err
	}

	app, _, err := c.api.CoreAPI.CoreApplicationsUpdate(ctx, currentSlug).ApplicationRequest(*req).Execute()
	if err != nil {
		return nil, extractAPIError(err, "failed to update application")
	}

	return appInfoFromResponse(app), nil
}

// DetachProvider removes the provider from an application, so no user can sign in to it
func (c *APIClient) DetachProvider(ctx context.Context, slug string) error {
	req := api.NewPatchedApplicationRequest()
	req.SetProviderNil()
	if _, _, err := c.api.CoreAPI.CoreApplicationsPartialUpdate(ctx, slug).PatchedApplicationRequest(*req).Execute(); err != nil {
		return extractAPIError(err, "failed to detach provider from application")
	}
	return nil
}

// DeleteApplication deletes an application by slug
func (c *APIClient) DeleteApplication(ctx context.Context, slug string) error {
	_, err := c.api.CoreAPI.CoreApplicationsDestroy(ctx, slug).Execute()
	if err != nil {
		return extractAPIError(err, "failed to delete application")
	}
	return nil
}
