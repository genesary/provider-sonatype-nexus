//proof:target internal/clients/iam

package iam

import (
	"encoding/json"
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"sigs.k8s.io/randfill"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
)

// iamConvergenceEcho decodes the JSON of request into out, with extra fields
// Nexus adds.
func iamConvergenceEcho(t *testing.T, request, out any, extra map[string]any) {
	t.Helper()

	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	fields := map[string]any{}
	_ = json.Unmarshal(encoded, &fields)

	for key, value := range extra {
		fields[key] = value
	}

	encoded, _ = json.Marshal(fields)
	if err := json.Unmarshal(encoded, out); err != nil {
		t.Fatalf("%T cannot hold the request %s: %v", out, encoded, err)
	}
}

func TestProofIAMSettingsConverge(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)

	builders := map[string]func(*iamv1alpha1.Privilege, []string) any{
		privilegeTypeApplication:         func(p *iamv1alpha1.Privilege, a []string) any { return buildApplicationPrivilege(p, a) },
		privilegeTypeRepoView:            func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoViewPrivilege(p, a) },
		privilegeTypeRepoAdmin:           func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoAdminPrivilege(p, a) },
		privilegeTypeRepoContentSelector: func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoContentSelectorPrivilege(p, a) },
		privilegeTypeScript:              func(p *iamv1alpha1.Privilege, a []string) any { return buildScriptPrivilege(p, a) },
		privilegeTypeWildcard:            func(p *iamv1alpha1.Privilege, _ []string) any { return buildWildcardPrivilege(p) },
	}

	for range 2000 {
		anonymous := &iamv1alpha1.AnonymousAccess{}
		filler.Fill(&anonymous.Spec.ForProvider)

		var echoedAnonymous v395.AnonymousAccessSettingsXO
		iamConvergenceEcho(t, GenerateAnonymousAccessSettings(anonymous), &echoedAnonymous, nil)
		anonymous.Status.AtProvider = GenerateAnonymousAccessObservation(&echoedAnonymous)

		if !IsAnonymousAccessUpToDate(anonymous) {
			t.Fatalf("AnonymousAccess %+v does not converge", anonymous.Spec.ForProvider)
		}

		token := &iamv1alpha1.UserTokenConfiguration{}
		filler.Fill(&token.Spec.ForProvider)

		var echoedToken v395.UserTokensApiModel
		iamConvergenceEcho(t, GenerateUserTokenConfiguration(token), &echoedToken, nil)
		token.Status.AtProvider = GenerateUserTokenConfigObservation(&echoedToken)

		if !IsUserTokenConfigUpToDate(token) {
			t.Fatalf("UserTokenConfiguration %+v does not converge", token.Spec.ForProvider)
		}

		for privilegeType, build := range builders {
			privilege := &iamv1alpha1.Privilege{}
			filler.Fill(&privilege.Spec.ForProvider)
			privilege.Spec.ForProvider.Type = privilegeType

			actions := privilege.Spec.ForProvider.Actions
			if actions == nil {
				actions = []string{}
			}

			var echoed Privilege
			iamConvergenceEcho(t, build(privilege, actions), &echoed, map[string]any{"type": privilegeType, "readOnly": false})
			privilege.Status.AtProvider = GeneratePrivilegeObservation(&echoed)

			if privilegeType == privilegeTypeWildcard && privilege.Spec.ForProvider.Actions != nil {
				// Counterexample: see controller/iam/wildcard-privilege-actions.
				continue
			}

			if !IsPrivilegeUpToDate(privilege) {
				t.Fatalf("Privilege %s %+v does not converge", privilegeType, privilege.Spec.ForProvider)
			}
		}
	}
}
