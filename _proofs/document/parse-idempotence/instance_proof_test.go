//proof:target internal/clients/instance

package instance

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

// idempotenceCertificate returns a PEM self-signed certificate and its key.
func idempotenceCertificate(t *testing.T, name string) ([]byte, []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	keyDER, _ := x509.MarshalECPrivateKey(key)

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
}

func TestProofParseCertificateIdempotent(t *testing.T) {
	first, key := idempotenceCertificate(t, "first")
	second, _ := idempotenceCertificate(t, "second")

	for _, lead := range [][]byte{nil, []byte("subject=CN = first\n"), key} {
		for _, trail := range [][]byte{nil, second, []byte("\n\n")} {
			for _, crlf := range []bool{false, true} {
				input := bytes.Join([][]byte{lead, first, trail}, nil)
				if crlf {
					input = []byte(strings.ReplaceAll(string(input), "\n", "\r\n"))
				}

				once, err := ParseCertificate(input)
				if err != nil {
					t.Fatalf("lead=%q crlf=%v: %v", lead, crlf, err)
				}

				twice, err := ParseCertificate(once)
				if err != nil || !bytes.Equal(once, twice) {
					t.Fatalf("lead=%q crlf=%v: not idempotent (%v)", lead, crlf, err)
				}

				if !SameCertificate(string(once), string(first)) {
					t.Fatalf("lead=%q crlf=%v: parsed another certificate", lead, crlf)
				}
			}
		}
	}
}
