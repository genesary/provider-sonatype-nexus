//proof:target internal/clients/iam

package iam

import (
	"slices"
	"testing"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
)

func TestProofIAMUnsetLists(t *testing.T) {
	held := []string{"held"}

	for _, spec := range [][]string{nil, {}, {"spec-value"}} {
		want := spec
		if spec == nil {
			want = held
		}

		role := &iamv1alpha1.Role{}
		role.Spec.ForProvider.Privileges, role.Spec.ForProvider.Roles = spec, spec
		current := &iamv1alpha1.RoleObservation{Privileges: held, Roles: held}
		request := GenerateRole(role, current)

		if request.Privileges == nil || request.Roles == nil || !slices.Equal(request.Privileges, want) || !slices.Equal(request.Roles, want) {
			t.Fatalf("Role %v: sent privileges %v roles %v, want %v", spec, request.Privileges, request.Roles, want)
		}

		user := &iamv1alpha1.User{}
		user.Spec.ForProvider.Roles = spec
		user.Status.AtProvider.Roles = held

		if update := GenerateUserUpdate(user); update.Roles == nil || !slices.Equal(update.Roles, want) {
			t.Fatalf("User %v: sent roles %v, want %v", spec, update.Roles, want)
		}

		if spec == nil {
			role.Status.AtProvider = iamv1alpha1.RoleObservation{Privileges: []string{"x", "y"}, Roles: []string{"z"}}
			if !IsRoleUpToDate(role) {
				t.Fatal("Role: unset lists are compared")
			}

			user.Status.AtProvider = iamv1alpha1.UserObservation{Roles: []string{"x", "y"}, Status: "active", Source: "default"}
			if !IsUserUpToDate(user) {
				t.Fatal("User: unset roles are compared")
			}
		}
	}
}
