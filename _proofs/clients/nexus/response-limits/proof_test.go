//proof:target internal/clients/nexus

package nexus

import (
	"bytes"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

// limitsChunkedReader serves n bytes in chunks of at most chunk bytes.
type limitsChunkedReader struct {
	left, chunk int
}

func (r *limitsChunkedReader) Read(p []byte) (int, error) {
	if r.left == 0 {
		return 0, io.EOF
	}

	n := min(len(p), r.chunk, r.left)
	for i := range n {
		p[i] = 'x'
	}

	r.left -= n

	return n, nil
}

func (*limitsChunkedReader) Close() error { return nil }

func TestProofLimitedBody(t *testing.T) {
	const limit = MaxResponseBytes

	for _, length := range []int{limit - 1, limit, limit + 1, 2 * limit} {
		for _, chunk := range []int{1 << 20, 4096, 7, 1} {
			if chunk < 4096 && length > limit+1 {
				continue // same path as length limit+1, only slower
			}

			for _, bufSize := range []int{1, 512, 32 << 10, 9 << 20} {
				if bufSize == 1 && chunk != 1 {
					continue
				}

				body := &limitedBody{ReadCloser: &limitsChunkedReader{left: length, chunk: chunk}, remaining: limit}
				buf := make([]byte, bufSize)
				delivered := 0

				var err error

				for err == nil {
					var n int

					n, err = body.Read(buf)
					delivered += n
				}

				tooLarge := strings.Contains(err.Error(), ErrResponseTooLarge)

				if length <= limit && (err != io.EOF || delivered != length) {
					t.Fatalf("n=%d chunk=%d buf=%d: delivered %d, err %v", length, chunk, bufSize, delivered, err)
				}

				if length > limit && (!tooLarge || delivered > limit+1) {
					t.Fatalf("n=%d chunk=%d buf=%d: delivered %d, err %v", length, chunk, bufSize, delivered, err)
				}

				if length > limit {
					if _, again := body.Read(buf); again == nil || !strings.Contains(again.Error(), ErrResponseTooLarge) {
						t.Fatalf("n=%d: read after the limit returned %v", length, again)
					}
				}
			}
		}
	}
}

func TestProofReadLimited(t *testing.T) {
	const limit = 1000

	for _, length := range []int{0, limit - 1, limit, limit + 1, 10 * limit} {
		data, err := ReadLimited(&limitsChunkedReader{left: length, chunk: 333}, limit)

		if length <= limit && (err != nil || len(data) != length) {
			t.Fatalf("n=%d: got %d bytes, err %v", length, len(data), err)
		}

		if length > limit && (err == nil || data != nil) {
			t.Fatalf("n=%d: got %d bytes, err %v", length, len(data), err)
		}
	}
}

func TestProofErrorBodyBounded(t *testing.T) {
	for range 20000 {
		raw := make([]byte, rand.IntN(4096))
		for i := range raw {
			raw[i] = byte(rand.IntN(256))
		}

		got := ErrorBody(bytes.NewReader(raw))
		if !utf8.ValidString(got) || len(got) > MaxErrorBodyBytes+3 {
			t.Fatalf("ErrorBody returned %d bytes, valid UTF-8 %v", len(got), utf8.ValidString(got))
		}
	}
}
