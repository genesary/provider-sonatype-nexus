//proof:target internal/helpers

package helpers

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestProofClampInt32(t *testing.T) {
	cases := map[int]int32{
		math.MinInt64:     math.MinInt32,
		math.MinInt32 - 1: math.MinInt32,
		math.MinInt32:     math.MinInt32,
		-1:                -1,
		0:                 0,
		1:                 1,
		math.MaxInt32:     math.MaxInt32,
		math.MaxInt32 + 1: math.MaxInt32,
		math.MaxInt64:     math.MaxInt32,
	}

	for in, want := range cases {
		if got := ClampInt32(in); got != want {
			t.Fatalf("ClampInt32(%d) = %d, want %d", in, got, want)
		}
	}

	for range 100000 {
		a, b := int(rand.Int64()), int(rand.Int64())
		if a > b {
			a, b = b, a
		}

		if ClampInt32(int(ClampInt32(a))) != ClampInt32(a) {
			t.Fatalf("ClampInt32 is not idempotent at %d", a)
		}

		if ClampInt32(a) > ClampInt32(b) {
			t.Fatalf("ClampInt32 is not monotone at %d <= %d", a, b)
		}
	}
}
