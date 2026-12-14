//proof:target internal/clients/iam

package iam

import (
	"encoding/json"
	"testing"

	"sigs.k8s.io/randfill"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
)

func TestProofPrivilegeConverges(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)

	builders := map[string]func(*iamv1alpha1.Privilege, []string) any{
		privilegeTypeApplication:         func(p *iamv1alpha1.Privilege, a []string) any { return buildApplicationPrivilege(p, a) },
		privilegeTypeRepoView:            func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoViewPrivilege(p, a) },
		privilegeTypeRepoAdmin:           func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoAdminPrivilege(p, a) },
		privilegeTypeRepoContentSelector: func(p *iamv1alpha1.Privilege, a []string) any { return buildRepoContentSelectorPrivilege(p, a) },
		privilegeTypeScript:              func(p *iamv1alpha1.Privilege, a []string) any { return buildScriptPrivilege(p, a) },
		privilegeTypeWildcard:            func(p *iamv1alpha1.Privilege, _ []string) any { return buildWildcardPrivilege(p) },
	}

	wildcardWithActions := 0

	for range 5000 {
		for privilegeType, build := range builders {
			privilege := &iamv1alpha1.Privilege{}
			filler.Fill(&privilege.Spec.ForProvider)
			privilege.Spec.ForProvider.Type = privilegeType

			if privilegeType == privilegeTypeWildcard && privilege.Spec.ForProvider.Actions != nil {
				wildcardWithActions++
			}

			// Update sends the spec actions, or the observed ones when unset.
			held := []string{"held"}
			actions := privilege.Spec.ForProvider.Actions
			if actions == nil {
				actions = held
			}

			// Nexus stores the request and reports it with the type and
			// readOnly it owns. A wildcard request carries no actions.
			fields := map[string]any{}
			encoded, _ := json.Marshal(build(privilege, actions))
			_ = json.Unmarshal(encoded, &fields)
			fields["type"], fields["readOnly"] = privilegeType, false
			encoded, _ = json.Marshal(fields)

			var echoed Privilege
			if err := json.Unmarshal(encoded, &echoed); err != nil {
				t.Fatal(err)
			}

			privilege.Status.AtProvider = GeneratePrivilegeObservation(&echoed)

			if !IsPrivilegeUpToDate(privilege) {
				t.Fatalf("%s privilege %+v reported as %+v: not up to date", privilegeType, privilege.Spec.ForProvider, privilege.Status.AtProvider)
			}
		}
	}

	if wildcardWithActions == 0 {
		t.Fatal("no wildcard privilege with actions was generated")
	}
}
