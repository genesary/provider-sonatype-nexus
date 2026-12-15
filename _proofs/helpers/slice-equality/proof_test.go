//proof:target internal/helpers

package helpers

import (
	"slices"
	"testing"
)

// allSlices returns every slice of length at most maxLen over alphabet.
func allSlices(alphabet []string, maxLen int) [][]string {
	out := [][]string{nil}
	frontier := [][]string{nil}

	for range maxLen {
		var next [][]string

		for _, prefix := range frontier {
			for _, letter := range alphabet {
				next = append(next, append(slices.Clone(prefix), letter))
			}
		}

		out = append(out, next...)
		frontier = next
	}

	return out
}

func sortedCopy(s []string) []string {
	c := slices.Clone(s)
	slices.Sort(c)

	return c
}

func TestProofSliceEquality(t *testing.T) {
	inputs := allSlices([]string{"a", "b", "c"}, 4)

	for _, a := range inputs {
		for _, b := range inputs {
			multiset := slices.Equal(sortedCopy(a), sortedCopy(b))
			if got := AreStringSlicesEqual(a, b); got != multiset {
				t.Fatalf("AreStringSlicesEqual(%q, %q) = %v, multiset equality is %v", a, b, got, multiset)
			}

			set := slices.Equal(slices.Compact(sortedCopy(a)), slices.Compact(sortedCopy(b)))
			if got := AreSlicesEqualDeDuped(a, b); got != set {
				t.Fatalf("AreSlicesEqualDeDuped(%q, %q) = %v, set equality is %v", a, b, got, set)
			}
		}
	}
}
