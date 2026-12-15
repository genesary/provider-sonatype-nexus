//proof:target internal/clients/content

package content

import (
	"encoding/json"
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"sigs.k8s.io/randfill"

	contentv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/content/v1alpha1"
)

func TestProofContentSettingsConverge(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)

	for range 2000 {
		rule := &contentv1alpha1.RoutingRule{}
		filler.Fill(&rule.Spec.ForProvider)

		echoedRule := GenerateRoutingRule(rule)
		observedRule := GenerateRoutingRuleObservation(echoedRule)

		if !IsRoutingRuleUpToDate(&rule.Spec.ForProvider, &observedRule) {
			t.Fatalf("RoutingRule %+v does not converge", rule.Spec.ForProvider)
		}

		selector := &contentv1alpha1.ContentSelector{}
		filler.Fill(&selector.Spec.ForProvider)

		encoded, _ := json.Marshal(GenerateContentSelector(selector))

		var echoedSelector v395.ContentSelectorApiResponse
		if err := json.Unmarshal(encoded, &echoedSelector); err != nil {
			t.Fatal(err)
		}

		if !IsContentSelectorUpToDate(selector, &echoedSelector) {
			t.Fatalf("ContentSelector %+v does not converge", selector.Spec.ForProvider)
		}

		policy := &contentv1alpha1.CleanupPolicy{}
		filler.Fill(&policy.Spec.ForProvider)

		if policy.Spec.ForProvider.Retain != nil {
			// Counterexample outside the int32 range: see
			// controller/cleanuppolicy/retain-convergence.
			*policy.Spec.ForProvider.Retain %= 1 << 31
		}

		if !IsCleanupPolicyUpToDate(policy, GenerateCleanupPolicy(policy)) {
			t.Fatalf("CleanupPolicy %+v does not converge", policy.Spec.ForProvider)
		}
	}
}
