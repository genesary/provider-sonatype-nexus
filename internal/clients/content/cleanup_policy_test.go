package content

import (
	"math"
	"testing"

	contentv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/content/v1alpha1"
)

// TestIsCleanupPolicyUpToDate_RetainClamped tests that a retain outside the
// int32 range matches the clamped value GenerateCleanupPolicy sends, and that
// any other observed value is drift.
func TestIsCleanupPolicyUpToDate_RetainClamped(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		retain   int
		observed int32
		want     bool
	}{
		"InRange":             {retain: 3, observed: 3, want: true},
		"InRangeDrift":        {retain: 3, observed: 4, want: false},
		"AboveInt32":          {retain: math.MaxInt32 + 1, observed: math.MaxInt32, want: true},
		"BelowInt32":          {retain: math.MinInt32 - 1, observed: math.MinInt32, want: true},
		"AboveInt32Drift":     {retain: math.MaxInt32 + 1, observed: 5, want: false},
		"Int32MaxIsUnchanged": {retain: math.MaxInt32, observed: math.MaxInt32, want: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cr := &contentv1alpha1.CleanupPolicy{}
			cr.Spec.ForProvider = contentv1alpha1.CleanupPolicyParameters{Name: "policy", Format: "maven2", Retain: new(tc.retain)}

			observed := GenerateCleanupPolicy(cr)
			observed.Retain = new(tc.observed)

			if got := IsCleanupPolicyUpToDate(cr, observed); got != tc.want {
				t.Errorf("IsCleanupPolicyUpToDate() = %t, want %t", got, tc.want)
			}
		})
	}
}
