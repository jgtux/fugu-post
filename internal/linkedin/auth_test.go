package linkedin

import (
	"net/url"
	"testing"
)

// The scope string carries spaces that must survive URL encoding as %20; a
// broken encoding here fails the authorization request server-side.
func TestBuildAuthURL_EncodesScopeAndCarriesState(t *testing.T) {
	raw := BuildAuthURL("client-123", "http://localhost:1234/callback", "abc123")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parsing %q: %v", raw, err)
	}
	q := u.Query()
	if u.Scheme+"://"+u.Host+u.Path != AuthBaseURL {
		t.Errorf("unexpected base URL: %s", raw)
	}
	if got := q.Get("scope"); got != Scopes {
		t.Errorf("scope = %q, want %q", got, Scopes)
	}
	if q.Get("response_type") != "code" {
		t.Errorf("response_type = %q, want code", q.Get("response_type"))
	}
	if q.Get("client_id") != "client-123" {
		t.Errorf("client_id = %q, want client-123", q.Get("client_id"))
	}
	if q.Get("state") != "abc123" {
		t.Errorf("state = %q, want abc123", q.Get("state"))
	}
}
