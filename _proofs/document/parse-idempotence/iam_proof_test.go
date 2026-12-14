//proof:target internal/clients/iam

package iam

import (
	"bytes"
	"math/rand/v2"
	"testing"
	"unicode"
)

func TestProofParseIdPMetadataIdempotent(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	pieces := []string{"\uFEFF", " ", "\t", "\r\n", "\u00a0", "\u2028", "<!-- c -->", "x", "<?xml version=\"1.0\"?>"}
	metadata := []string{
		`<md:EntityDescriptor xmlns:md="urn:oasis:names:tc:SAML:2.0:metadata" entityID="idp"/>`,
		`<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata">` + "\uFEFF" + `</EntityDescriptor>`,
	}

	wrap := func() string {
		var out bytes.Buffer
		for range random.IntN(5) {
			out.WriteString(pieces[random.IntN(len(pieces))])
		}

		return out.String()
	}

	accepted := 0

	for range 200_000 {
		input := wrap() + metadata[random.IntN(len(metadata))] + wrap()

		once, err := ParseIdPMetadata([]byte(input))
		if err != nil {
			continue
		}

		accepted++

		// I2: no byte order mark or whitespace around the output.
		first, last := bytes.Runes(once)[0], bytes.Runes(once)[len(bytes.Runes(once))-1]
		for _, r := range []rune{first, last} {
			if unicode.IsSpace(r) || r == '\uFEFF' {
				t.Fatalf("%q: output %q starts or ends with %q", input, once, r)
			}
		}

		// I1: the output is a fixed point.
		twice, err := ParseIdPMetadata(once)
		if err != nil || !bytes.Equal(once, twice) {
			t.Fatalf("%q: output %q reparsed to %q, %v", input, once, twice, err)
		}
	}

	if accepted < 10_000 {
		t.Fatalf("only %d inputs accepted: the search does not exercise the parser", accepted)
	}
}
