package linkedin

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const (
	AuthBaseURL  = "https://www.linkedin.com/oauth/v2/authorization"
	TokenBaseURL = "https://www.linkedin.com/oauth/v2/accessToken"

	// Scopes: openid+profile resolve the member URN; w_member_social posts on
	// the member's behalf. All three are self-serve (Open Permissions), so the
	// app needs no LinkedIn review.
	Scopes = "openid profile w_member_social"
)

// Token is the access token LinkedIn returns, with its expiry resolved to a
// wall-clock time so the cache can reason about validity without knowing the
// issuance moment.
type Token struct {
	AccessToken string
	ExpiresAt   time.Time
}

// BuildAuthURL assembles the authorization URL. Values are encoded here, not
// interpolated, because scope contains spaces that must become %20.
func BuildAuthURL(clientID, redirectURI, state string) string {
	v := url.Values{}
	v.Set("response_type", "code")
	v.Set("client_id", clientID)
	v.Set("redirect_uri", redirectURI)
	v.Set("state", state)
	v.Set("scope", Scopes)
	return AuthBaseURL + "?" + v.Encode()
}

// StartOAuthFlow runs the full authorization-code flow. This process serves
// one request on the redirect URI's localhost port, prints the authorization
// URL, and exchanges the returned code for a token. State binds the browser
// redirect to this run; it never needs to touch disk because listener and
// verifier live in the same process.
func StartOAuthFlow(ctx context.Context, clientID, clientSecret, redirectURI string) (*Token, error) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return nil, fmt.Errorf("linkedin: bad redirect_uri: %w", err)
	}
	if host := u.Hostname(); host != "localhost" && host != "127.0.0.1" {
		// The CLI captures the browser redirect itself; a non-local redirect
		// would send the code somewhere this process cannot read.
		return nil, errors.New("linkedin: redirect_uri must point at localhost for the CLI flow")
	}

	state, err := randomState()
	if err != nil {
		return nil, fmt.Errorf("linkedin: generating state: %w", err)
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(u.Path, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if e := q.Get("error"); e != "" {
			errCh <- fmt.Errorf("linkedin: authorization denied: %s (%s)", e, q.Get("error_description"))
			http.Error(w, "Authorization failed — check the terminal.", http.StatusBadRequest)
			return
		}
		if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			errCh <- errors.New("linkedin: state mismatch — the redirect does not belong to this run")
			http.Error(w, "State mismatch.", http.StatusBadRequest)
			return
		}
		code := q.Get("code")
		if code == "" {
			errCh <- errors.New("linkedin: redirect arrived without a code")
			http.Error(w, "Missing code.", http.StatusBadRequest)
			return
		}
		// Small courtesy page; LinkedIn's own apps do the same.
		fmt.Fprint(w, `<meta http-equiv="refresh" content="3;url=https://www.linkedin.com"><p>Authorized. You can close this tab.</p>`)
		codeCh <- code
	})

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", u.Port()))
	if err != nil {
		return nil, fmt.Errorf("linkedin: listening on %s: %w (another process may hold the port)", redirectURI, err)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shCtx)
	}()

	authURL := BuildAuthURL(clientID, redirectURI, state)
	fmt.Println("Open this URL in your browser:")
	fmt.Println()
	fmt.Println(authURL)
	fmt.Println()
	fmt.Printf("Waiting for the redirect on %s (up to 2 minutes)...\n", redirectURI)
	openBrowser(authURL)

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		return nil, err
	case <-time.After(2 * time.Minute):
		return nil, errors.New("linkedin: timed out waiting for authorization")
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return ExchangeCode(ctx, clientID, clientSecret, redirectURI, code)
}

// ExchangeCode swaps the authorization code for an access token. Failures
// come back with LinkedIn's own error text, because redirect_uri mismatches
// are the usual culprit and the message names it.
func ExchangeCode(ctx context.Context, clientID, clientSecret, redirectURI, code string) (*Token, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenBaseURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("linkedin: building token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := defaultHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("linkedin: token request: %w", err)
	}
	defer resp.Body.Close()

	var raw struct {
		AccessToken      string `json:"access_token"`
		ExpiresIn        int64  `json:"expires_in"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("linkedin: decoding token response (HTTP %d): %w", resp.StatusCode, err)
	}
	if raw.Error != "" {
		return nil, fmt.Errorf("linkedin: token exchange failed: %s (%s)", raw.Error, raw.ErrorDescription)
	}
	if raw.AccessToken == "" {
		return nil, fmt.Errorf("linkedin: token exchange returned no token (HTTP %d)", resp.StatusCode)
	}
	return &Token{
		AccessToken: raw.AccessToken,
		ExpiresAt:   time.Now().Add(time.Duration(raw.ExpiresIn) * time.Second),
	}, nil
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// openBrowser tries the usual openers and silently gives up: the URL is
// printed either way, so failure here is never fatal.
func openBrowser(rawURL string) {
	for _, opener := range []string{"xdg-open", "open", "start"} {
		if _, err := exec.LookPath(opener); err != nil {
			continue
		}
		if err := exec.Command(opener, rawURL).Start(); err == nil {
			return
		}
	}
}
