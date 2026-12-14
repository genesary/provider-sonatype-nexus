//proof:target internal/document

package document

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	crfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	nexusv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/v1alpha1"
)

func TestProofEndpointCredentialsNoDowngrade(t *testing.T) {
	var plainHits atomic.Int32

	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		plainHits.Add(1)
		_, _ = w.Write([]byte("document"))
	}))
	defer plain.Close()

	var secureAuth atomic.Value

	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case strings.HasPrefix(req.URL.Path, "/to-plain/"):
			// After hops https redirects, leave for plain HTTP.
			if hops := strings.Count(req.URL.Path, "x"); hops > 0 {
				http.Redirect(w, req, strings.Replace(req.URL.Path, "x", "", 1), http.StatusFound)
			} else {
				http.Redirect(w, req, plain.URL+"/document", http.StatusFound)
			}
		case req.URL.Path == "/to-secure":
			http.Redirect(w, req, "/document", http.StatusMovedPermanently)
		default:
			secureAuth.Store(req.Header.Get("Authorization"))
			_, _ = w.Write([]byte("document"))
		}
	}))
	defer secure.Close()

	transport := endpointClient.Transport
	endpointClient.Transport = secure.Client().Transport

	defer func() { endpointClient.Transport = transport }()

	kube := crfake.NewClientBuilder().WithObjects(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "token", Namespace: "ns"},
		Data:       map[string][]byte{"token": []byte("s3cr3t")},
	}).Build()
	creds := &nexusv1alpha1.EndpointCredentials{PasswordSecretRef: &xpv2.LocalSecretKeySelector{
		LocalSecretReference: xpv2.LocalSecretReference{Name: "token"}, Key: "token",
	}}

	// A downgrade after 0 to 8 https redirects is refused before contacting
	// the plain server.
	for hops := range 9 {
		path := "/to-plain/" + strings.Repeat("x", hops)

		if _, err := fetch(context.Background(), kube, "ns", secure.URL+path, creds); err == nil {
			t.Fatalf("%s: the fetch followed the redirect to http", path)
		}
	}

	if hits := plainHits.Load(); hits != 0 {
		t.Fatalf("the plain HTTP server was contacted %d times", hits)
	}

	// An https → https redirect is still followed, with the credentials.
	got, err := fetch(context.Background(), kube, "ns", secure.URL+"/to-secure", creds)
	if err != nil || string(got) != "document" {
		t.Fatalf("https redirect: got %q, %v", got, err)
	}

	if auth, _ := secureAuth.Load().(string); auth != "Bearer s3cr3t" {
		t.Fatalf("https redirect target received Authorization %q", auth)
	}
}
