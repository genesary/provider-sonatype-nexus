//proof:target internal/clients/nexus

package nexus

import (
	"fmt"
	"math/rand/v2"
	"net/url"
	"strings"
	"testing"

	"github.com/pkg/errors"
)

// urlRedactionSecret are the letters of the secret parts of a generated URL.
// No error message of net/url, net/http or this package contains them.
const urlRedactionSecret = "QWZJK"

func TestProofURLRedaction(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	alphabet := []byte(urlRedactionSecret + "%:@ []/0aF")

	draw := func(letters []byte, maxLen int) string {
		var out strings.Builder
		for range random.IntN(maxLen + 1) {
			out.WriteByte(letters[random.IntN(len(letters))])
		}

		return out.String()
	}

	for range 200_000 {
		rawURL := "https://user:" + draw(alphabet, 8) + "@nexus.example/p"
		if random.IntN(2) == 0 {
			rawURL += "?token=" + draw([]byte(urlRedactionSecret), 4)
		}

		if random.IntN(2) == 0 {
			rawURL += "#" + draw([]byte(urlRedactionSecret), 4)
		}

		// The bytes the message may hold: those of the scheme, host and path.
		var public string
		if parsed, err := url.Parse(rawURL); err == nil {
			public = parsed.Scheme + parsed.Host + parsed.Path
		}

		var errs []error
		if _, err := ParseURL(rawURL); err != nil {
			errs = append(errs, err)
		}

		newURLErr := func() error {
			if _, err := url.Parse(rawURL); err != nil {
				return err
			}

			return &url.Error{Op: "Get", URL: rawURL, Err: errors.New("dial tcp 192.0.2.1:443: connect: connection refused")}
		}

		errs = append(errs,
			RedactURLError(newURLErr()),
			RedactURLError(fmt.Errorf("fetch: %w", newURLErr())),
			RedactURLError(errors.Wrap(newURLErr(), "fetch")),
		)

		for _, err := range errs {
			for _, letter := range err.Error() {
				if strings.ContainsRune(urlRedactionSecret, letter) && !strings.ContainsRune(public, letter) {
					t.Fatalf("%s: the redacted error %q holds %q", rawURL, err, letter)
				}
			}
		}
	}
}
