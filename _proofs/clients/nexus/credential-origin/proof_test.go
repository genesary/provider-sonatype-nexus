//proof:target internal/clients/nexus

package nexus

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// originRecorder records whether each request carried an Authorization header.
type originRecorder struct {
	mu   sync.Mutex
	auth map[string]bool
}

func (r *originRecorder) record(name string, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.auth[name] = req.Header.Get("Authorization") != ""
}

func TestProofCredentialsOnlyToNexusOrigin(t *testing.T) {
	recorder := &originRecorder{auth: map[string]bool{}}

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		recorder.record("other", req)
		_, _ = io.WriteString(w, "{}")
	}))
	defer other.Close()

	var nexusURL string

	nexus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/service/rest/v1/to-other":
			recorder.record("nexus-redirecting", req)
			http.Redirect(w, req, other.URL+"/landing", http.StatusFound)
		case "/service/rest/v1/to-self":
			recorder.record("nexus-redirecting-self", req)
			http.Redirect(w, req, nexusURL+"/service/rest/v1/landing", http.StatusFound)
		default:
			recorder.record("nexus-landing", req)
			_, _ = io.WriteString(w, "{}")
		}
	}))
	defer nexus.Close()

	nexusURL = nexus.URL

	api, err := NewClient(Credentials{URL: nexus.URL, Username: "admin", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}

	httpClient := api.GetConfig().HTTPClient

	for _, path := range []string{"/service/rest/v1/to-other", "/service/rest/v1/to-self"} {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, nexus.URL+path, nil)

		resp, err := httpClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}

		_ = resp.Body.Close()
	}

	want := map[string]bool{"nexus-redirecting": true, "nexus-redirecting-self": true, "nexus-landing": true, "other": false}
	for name, auth := range want {
		if got, seen := recorder.auth[name]; !seen || got != auth {
			t.Errorf("%s: authorization sent = %v (seen %v), want %v", name, got, seen, auth)
		}
	}

	// Same host, other scheme.
	var sawAuth bool

	transport := &apiTransport{
		base: originRoundTripper(func(req *http.Request) (*http.Response, error) {
			sawAuth = req.Header.Get("Authorization") != ""

			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
		scheme: "https", host: "nexus.example", username: "admin", password: "secret",
	}

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://nexus.example/service/rest", nil)
	if _, err := transport.RoundTrip(req); err != nil {
		t.Fatal(err)
	}

	if sawAuth {
		t.Error("credentials sent to http://nexus.example while configured for https")
	}
}

// originRoundTripper adapts a function to http.RoundTripper.
type originRoundTripper func(*http.Request) (*http.Response, error)

func (f originRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
