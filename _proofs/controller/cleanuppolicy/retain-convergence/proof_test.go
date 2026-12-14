//proof:target internal/clients/content

package content

import (
	"math"
	"math/rand/v2"
	"testing"

	contentv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/content/v1alpha1"
)

func TestProofRetainConverges(t *testing.T) {
	random := rand.New(rand.NewPCG(5, 6))

	values := []int{0, 1, -1, math.MaxInt32, math.MaxInt32 + 1, math.MinInt32, math.MinInt32 - 1, math.MaxInt, math.MinInt}
	for range 100_000 {
		values = append(values, int(random.Uint64()), random.IntN(1<<20))
	}

	for _, retain := range values {
		cr := &contentv1alpha1.CleanupPolicy{}
		cr.Spec.ForProvider = contentv1alpha1.CleanupPolicyParameters{Name: "policy", Format: "maven2", Retain: new(retain)}

		// Nexus stores and reports what it was sent.
		sent := GenerateCleanupPolicy(cr)
		if !IsCleanupPolicyUpToDate(cr, sent) {
			t.Fatalf("retain %d, sent and reported as %d: not up to date", retain, sent.GetRetain())
		}

		// Any other reported value is drift.
		other := *sent
		other.Retain = new(sent.GetRetain() ^ int32(1+random.IntN(math.MaxInt32)))

		if IsCleanupPolicyUpToDate(cr, &other) {
			t.Fatalf("retain %d, sent %d, reported as %d: up to date", retain, sent.GetRetain(), other.GetRetain())
		}
	}
}
