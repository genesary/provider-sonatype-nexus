//proof:target internal/document

package document

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	crfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
	nexusv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/v1alpha1"
)

func TestProofSourcePrecedenceAndCacheScope(t *testing.T) {
	const ns = "ns"

	served := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("fetched"))
	}))
	defer served.Close()

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer down.Close()

	digest := func(url string) string {
		sum := sha256.Sum256([]byte(url))

		return hex.EncodeToString(sum[:])
	}

	owner := &instancev1alpha1.License{
		ObjectMeta: metav1.ObjectMeta{Name: "owner", Namespace: ns},
		Spec: instancev1alpha1.LicenseSpec{ManagedResourceSpec: xpv2.ManagedResourceSpec{
			WriteConnectionSecretToReference: &xpv2.LocalSecretReference{Name: "cache"},
		}},
	}

	for _, inline := range []bool{false, true} {
		for _, withSecret := range []bool{false, true} {
			for _, endpoint := range []string{"", "up", "down"} {
				for _, cache := range []string{"none", "same", "other", "legacy"} {
					url := map[string]string{"up": served.URL, "down": down.URL}[endpoint]

					objs := []client.Object{&corev1.Secret{
						ObjectMeta: metav1.ObjectMeta{Name: "doc", Namespace: ns},
						Data:       map[string][]byte{"key": []byte("from-secret")},
					}}

					cacheData := map[string][]byte{"cached": []byte("from-cache")}

					switch cache {
					case "same":
						cacheData[endpointKey] = []byte(digest(url))
					case "other":
						cacheData[endpointKey] = []byte(digest("https://elsewhere.example/doc"))
					}

					if cache != "none" {
						objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: ns}, Data: cacheData})
					}

					source := Source{Key: "cached", From: &nexusv1alpha1.DocumentSource{}}
					if inline {
						source.Inline = new("inline")
					}

					if withSecret {
						source.From.SecretRef = &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "doc"}, Key: "key"}
					}

					if endpoint != "" {
						source.From.EndpointURL = &url
					}

					kube := crfake.NewClientBuilder().WithObjects(objs...).Build()
					got, err := source.Read(context.Background(), kube, owner)
					label := []any{inline, withSecret, endpoint, cache}

					var want string

					switch {
					case inline:
						want = "inline"
					case withSecret:
						want = "from-secret"
					case endpoint == "up":
						want = "fetched"
					case endpoint == "down" && (cache == "same" || cache == "legacy"):
						want = "from-cache"
					}

					if want == "" {
						if err == nil {
							t.Fatalf("%v: got %q, want an error", label, got.Data)
						}

						continue
					}

					if err != nil || string(got.Data) != want {
						t.Fatalf("%v: got %q, %v; want %q", label, got.Data, err, want)
					}

					record, recorded := got.ConnectionDetails[endpointKey]

					trusted := endpoint == "up" || (want == "from-cache" && cache == "same")
					if endpoint != "" && !withSecret && !inline && recorded != trusted {
						t.Fatalf("%v: endpoint recorded = %v, want %v", label, recorded, trusted)
					}

					if recorded && endpoint != "" && !withSecret && string(record) != digest(url) {
						t.Fatalf("%v: recorded %q, want the digest of the endpoint", label, record)
					}

					for key, value := range got.ConnectionDetails {
						if url != "" && bytes.Contains(value, []byte(url)) {
							t.Fatalf("%v: connection detail %s holds the URL", label, key)
						}
					}
				}
			}
		}
	}
}
