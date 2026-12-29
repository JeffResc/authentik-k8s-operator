package authentik

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// validatingTransport is an http.RoundTripper that rejects responses that a
// proxy in front of Authentik sent. The operator acts on a 404 as proof that an
// object does not exist, so it must come from Authentik itself.
type validatingTransport struct {
	next http.RoundTripper
}

func (t *validatingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	success := resp.StatusCode >= 200 && resp.StatusCode < 300 && resp.StatusCode != http.StatusNoContent
	if !success && resp.StatusCode != http.StatusNotFound {
		return resp, nil
	}

	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))

	if success && len(body) == 0 {
		return nil, fmt.Errorf("unexpected empty response with status %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound && !isAuthentikNotFound(body) {
		return nil, fmt.Errorf("404 response does not come from Authentik")
	}
	return resp, nil
}

// isAuthentikNotFound reports whether body is the error object that the
// Authentik API sends with a 404, for example {"detail":"Not found."}.
func isAuthentikNotFound(body []byte) bool {
	var apiError struct {
		Detail string `json:"detail"`
	}
	return json.Unmarshal(body, &apiError) == nil && apiError.Detail != ""
}
