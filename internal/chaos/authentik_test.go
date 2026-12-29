package chaos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// object is a JSON object as stored by and returned from the fake Authentik API.
type object = map[string]any

// requestLatency is the simulated round-trip time of every Authentik request.
const requestLatency = 20 * time.Millisecond

// fakeAuthentik is a stateful in-memory Authentik API. It is also the
// http.RoundTripper the operator's client uses, so that faults can be injected
// at the transport level and no real network I/O happens.
//
// It enforces the constraints the operator relies on: provider names, group
// names, and application slugs are unique, and deleting an application or a
// group deletes its bindings.
type fakeAuthentik struct {
	mu     sync.Mutex
	nextID int

	oauth2, saml, apps, groups, bindings []object
	// named holds the notification objects of the event webhook, keyed by API path.
	named map[string][]object

	faultMu  sync.Mutex
	faults   []*fault
	requests []time.Time
	// afterRequest is called after a request was processed, before the client sees the response.
	afterRequest func()
}

func newFakeAuthentik() *fakeAuthentik {
	a := &fakeAuthentik{nextID: 1, named: map[string][]object{}}
	for _, name := range []string{"staff", "admins"} {
		a.groups = append(a.groups, a.newGroup(object{"name": name}))
	}
	return a
}

// --- Fault injection ---

// fault changes the outcome of matching requests. A limit of 0 means no limit.
type fault struct {
	match func(*http.Request) bool
	apply func(req *http.Request, process func() *http.Response) (*http.Response, error)
	limit int
	hits  int
}

// inject activates a fault and returns a function that removes it.
func (a *fakeAuthentik) inject(f *fault) (remove func()) {
	a.faultMu.Lock()
	defer a.faultMu.Unlock()
	a.faults = append(a.faults, f)
	return func() {
		a.faultMu.Lock()
		defer a.faultMu.Unlock()
		a.faults = slices.DeleteFunc(a.faults, func(g *fault) bool { return g == f })
	}
}

func (a *fakeAuthentik) activeFault(req *http.Request) *fault {
	a.faultMu.Lock()
	defer a.faultMu.Unlock()
	a.requests = append(a.requests, time.Now())
	for _, f := range a.faults {
		if (f.limit == 0 || f.hits < f.limit) && f.match(req) {
			f.hits++
			return f
		}
	}
	return nil
}

func (a *fakeAuthentik) requestTimes() []time.Time {
	a.faultMu.Lock()
	defer a.faultMu.Unlock()
	return slices.Clone(a.requests)
}

// RoundTrip implements http.RoundTripper.
func (a *fakeAuthentik) RoundTrip(req *http.Request) (*http.Response, error) {
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-time.After(requestLatency):
	}

	process := func() *http.Response {
		if req.Body == nil {
			req.Body = http.NoBody
		}
		rec := httptest.NewRecorder()
		a.ServeHTTP(rec, req)
		return rec.Result()
	}

	f := a.activeFault(req)
	var resp *http.Response
	var err error
	if f != nil {
		resp, err = f.apply(req, process)
	} else {
		resp = process()
	}
	a.faultMu.Lock()
	afterRequest := a.afterRequest
	a.faultMu.Unlock()
	if afterRequest != nil {
		afterRequest()
	}
	if err == nil && req.Context().Err() != nil {
		return nil, req.Context().Err()
	}
	return resp, err
}

func anyRequest(*http.Request) bool { return true }

func requestTo(method, pathPart string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		return r.Method == method && strings.Contains(r.URL.Path, pathPart)
	}
}

func response(status int, contentType, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Proto:      "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: http.Header{"Content-Type": {contentType}},
		Body:   io.NopCloser(strings.NewReader(body)),
	}
}

type applyFunc = func(*http.Request, func() *http.Response) (*http.Response, error)

// respond answers without processing the request.
func respond(status int, contentType, body string) applyFunc {
	return func(*http.Request, func() *http.Response) (*http.Response, error) {
		return response(status, contentType, body), nil
	}
}

// commitThenFail processes the request, then loses the response behind a 502.
func commitThenFail(_ *http.Request, process func() *http.Response) (*http.Response, error) {
	_ = process().Body.Close()
	return response(http.StatusBadGateway, "text/html", "<html>502 Bad Gateway</html>"), nil
}

// truncateBody processes the request and cuts the response body in half.
func truncateBody(_ *http.Request, process func() *http.Response) (*http.Response, error) {
	resp := process()
	body, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(body[:len(body)/2]))
	return resp, nil
}

// hang never answers. The request ends only if the client gives up.
func hang(req *http.Request, _ func() *http.Response) (*http.Response, error) {
	<-req.Context().Done()
	return nil, req.Context().Err()
}

// --- API ---

func (a *fakeAuthentik) id() int {
	a.nextID++
	return a.nextID
}

func (a *fakeAuthentik) uuid() string {
	return fmt.Sprintf("00000000-0000-4000-8000-%012d", a.id())
}

func (a *fakeAuthentik) newGroup(req object) object {
	return merge(object{
		"pk": a.uuid(), "num_pk": 1, "parents_obj": []any{}, "users_obj": []any{},
		"roles_obj": []any{}, "inherited_roles_obj": []any{}, "children": []any{}, "children_obj": []any{},
	}, req)
}

func (a *fakeAuthentik) newProvider(req object) object {
	id := a.id()
	return merge(object{
		"pk": id, "component": "", "assigned_application_slug": nil, "assigned_application_name": nil,
		"assigned_backchannel_application_slug": nil, "assigned_backchannel_application_name": nil,
		"verbose_name": "", "verbose_name_plural": "", "meta_model_name": "",
		"client_id": fmt.Sprintf("client-id-%d", id), "client_secret": fmt.Sprintf("client-secret-%d", id),
	}, req)
}

func (a *fakeAuthentik) newSAMLProvider(req object) object {
	p := a.newProvider(req)
	delete(p, "client_id")
	delete(p, "client_secret")
	for _, k := range []string{
		"url_download_metadata", "url_issuer", "url_unified", "url_unified_init", "url_sso_post",
		"url_sso_redirect", "url_sso_init", "url_slo_post", "url_slo_redirect",
	} {
		p[k] = ""
	}
	return p
}

func (a *fakeAuthentik) newApp(req object) object {
	id := a.uuid()
	return merge(object{
		"pk": id, "pbm_uuid": id, "provider_obj": nil, "backchannel_providers_obj": []any{},
		"launch_url": nil, "meta_icon_url": nil, "meta_icon_themed_urls": nil,
	}, req)
}

func (a *fakeAuthentik) newBinding(req object) object {
	return merge(object{
		"pk": a.uuid(), "policy_obj": nil, "group_obj": nil, "user_obj": nil, "expires": nil, "expiring": false,
	}, req)
}

func (a *fakeAuthentik) newNamed(req object) object {
	return merge(object{
		"pk": a.uuid(), "mode_verbose": "", "destination_group_obj": nil, "component": "", "verbose_name": "",
		"verbose_name_plural": "", "meta_model_name": "", "bound_to": 0, "expression": "",
		"last_updated": "2026-01-01T00:00:00Z",
	}, req)
}

func merge(base, over object) object {
	for k, v := range over {
		base[k] = v
	}
	return base
}

// ServeHTTP implements http.Handler.
func (a *fakeAuthentik) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	path := strings.Trim(strings.TrimPrefix(req.URL.Path, "/api/v3/"), "/")
	parts := strings.Split(path, "/")

	switch {
	case strings.HasPrefix(path, "flows/instances/"):
		writeJSON(w, http.StatusOK, object{
			"pk": "flow-" + parts[2], "policybindingmodel_ptr_id": "", "name": parts[2], "slug": parts[2], "title": "",
			"designation": "authorization", "background_url": "", "background_themed_urls": nil, "stages": []any{},
			"policies": []any{}, "cache_count": 0, "export_url": "",
		})
	case path == "propertymappings/provider/scope":
		scope := req.URL.Query().Get("scope_name")
		writeList(w, []object{{
			"pk": "scope-" + scope, "name": scope, "expression": "", "component": "", "verbose_name": "",
			"verbose_name_plural": "", "meta_model_name": "", "scope_name": scope,
		}})
	case strings.HasSuffix(path, "/setup_urls"):
		base := "https://authentik.test/" + parts[2]
		writeJSON(w, http.StatusOK, object{
			"issuer": base + "/issuer", "authorize": base + "/authorize", "token": base + "/token",
			"user_info": base + "/userinfo", "provider_info": base + "/provider-info", "logout": base + "/logout",
			"jwks": base + "/jwks", "dcr_registration": nil,
		})
	case path == "core/brands/current":
		writeJSON(w, http.StatusOK, object{
			"matched_domain": "", "branding_title": "", "branding_logo": "", "branding_logo_themed_urls": nil,
			"branding_favicon": "", "branding_favicon_themed_urls": nil, "branding_custom_css": "", "branding_map_tiles": "",
			"ui_footer_links": []object{}, "ui_theme": "automatic", "default_locale": "",
			"flags": object{"flows_continuous_login": false},
		})
	case strings.HasSuffix(path, "/metadata"):
		writeJSON(w, http.StatusOK, object{"metadata": "<EntityDescriptor id=\"" + parts[2] + "\"/>"})
	case strings.HasPrefix(path, "providers/oauth2"):
		serveCollection(w, req, parts[2:], &a.oauth2, "pk", "name", a.newProvider)
	case strings.HasPrefix(path, "providers/saml"):
		serveCollection(w, req, parts[2:], &a.saml, "pk", "name", a.newSAMLProvider)
	case strings.HasPrefix(path, "core/groups") && strings.HasSuffix(path, "/used_by"):
		usedBy := []object{}
		for _, b := range a.bindings {
			if b["group"] == parts[2] {
				usedBy = append(usedBy, object{
					"app": "authentik_policies", "model_name": "policybinding", "pk": b["pk"], "name": "", "action": "cascade",
				})
			}
		}
		writeJSON(w, http.StatusOK, usedBy)
	case strings.HasPrefix(path, "core/groups"):
		serveCollection(w, req, parts[2:], &a.groups, "pk", "name", a.newGroup)
		a.deleteOrphanedBindings()
	case strings.HasPrefix(path, "policies/bindings"):
		serveCollection(w, req, parts[2:], &a.bindings, "pk", "", a.newBinding)
	case strings.HasPrefix(path, "core/applications"):
		serveCollection(w, req, parts[2:], &a.apps, "slug", "slug", a.newApp)
		a.bindings = slices.DeleteFunc(a.bindings, func(b object) bool {
			return strings.HasPrefix(str(b["target"]), "0000") && b["group"] != nil &&
				!slices.ContainsFunc(a.apps, func(app object) bool { return app["pk"] == b["target"] })
		})
	case len(parts) >= 2 && (parts[0] == "events" || parts[1] == "event_matcher" || parts[1] == "notification"):
		key := parts[0] + "/" + parts[1]
		items := a.named[key]
		serveCollection(w, req, parts[2:], &items, "pk", "name", a.newNamed)
		a.named[key] = items
	default:
		writeJSON(w, http.StatusNotFound, object{"detail": "unhandled path " + path})
	}
}

// serveCollection implements list, create, retrieve, update, and delete.
func serveCollection(w http.ResponseWriter, req *http.Request, rest []string, items *[]object, idKey, uniqueKey string, create func(object) object) {
	if len(rest) == 0 {
		switch req.Method {
		case http.MethodGet:
			var out []object
			for _, item := range *items {
				if matchesQuery(item, req) {
					out = append(out, item)
				}
			}
			writeList(w, out)
		case http.MethodPost:
			body := readJSON(req)
			if uniqueKey != "" && slices.ContainsFunc(*items, func(o object) bool { return o[uniqueKey] == body[uniqueKey] }) {
				writeJSON(w, http.StatusBadRequest, object{uniqueKey: []string{"This field must be unique."}})
				return
			}
			item := create(body)
			*items = append(*items, item)
			writeJSON(w, http.StatusCreated, item)
		}
		return
	}

	i := slices.IndexFunc(*items, func(o object) bool { return str(o[idKey]) == rest[0] })
	if i < 0 {
		writeJSON(w, http.StatusNotFound, object{"detail": "Not found."})
		return
	}
	switch req.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, (*items)[i])
	case http.MethodPut, http.MethodPatch:
		merge((*items)[i], readJSON(req))
		writeJSON(w, http.StatusOK, (*items)[i])
	case http.MethodDelete:
		*items = slices.Delete(*items, i, i+1)
		w.WriteHeader(http.StatusNoContent)
	}
}

func matchesQuery(item object, req *http.Request) bool {
	for _, k := range []string{"name", "target"} {
		if want := req.URL.Query().Get(k); want != "" && str(item[k]) != want {
			return false
		}
	}
	return true
}

func str(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func readJSON(req *http.Request) object {
	out := object{}
	if err := json.NewDecoder(req.Body).Decode(&out); err != nil {
		panic(fmt.Sprintf("operator sent invalid JSON to %s: %v", req.URL.Path, err))
	}
	return out
}

func writeList(w http.ResponseWriter, items []object) {
	if items == nil {
		items = []object{}
	}
	writeJSON(w, http.StatusOK, object{
		"pagination": object{
			"next": 0, "previous": 0, "count": len(items), "current": 1, "total_pages": 1, "start_index": 1, "end_index": len(items),
		},
		"results": items, "autocomplete": object{},
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// --- Inspection ---

// find returns copies of the stored objects whose key has the given value.
func (a *fakeAuthentik) find(items *[]object, key, value string) []object {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []object
	for _, o := range *items {
		if str(o[key]) == value {
			out = append(out, merge(object{}, o))
		}
	}
	return out
}

// deleteOrphanedBindings deletes the bindings of deleted groups. The caller holds the lock.
func (a *fakeAuthentik) deleteOrphanedBindings() {
	a.bindings = slices.DeleteFunc(a.bindings, func(b object) bool {
		return b["group"] != nil && !slices.ContainsFunc(a.groups, func(g object) bool { return g["pk"] == b["group"] })
	})
}

// deleteGroup deletes a group like an Authentik administrator does.
func (a *fakeAuthentik) deleteGroup(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.groups = slices.DeleteFunc(a.groups, func(g object) bool { return g["name"] == name })
	a.deleteOrphanedBindings()
}

// addGroup creates a group like an Authentik administrator does.
func (a *fakeAuthentik) addGroup(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.groups = append(a.groups, a.newGroup(object{"name": name}))
}

// boundGroups returns the names of the groups bound to the application, sorted.
func (a *fakeAuthentik) boundGroups(appSlug string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	names := []string{}
	for _, app := range a.apps {
		for _, b := range a.bindings {
			for _, g := range a.groups {
				if app["slug"] == appSlug && b["target"] == app["pk"] && b["group"] == g["pk"] {
					names = append(names, str(g["name"]))
				}
			}
		}
	}
	slices.Sort(names)
	return names
}
