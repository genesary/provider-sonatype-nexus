//proof:target internal/clients/iam

package iam

import (
	"slices"
	"testing"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
)

// setValuedLists returns every list of length 0 to 4 over {a, b, c}.
func setValuedLists() [][]string {
	lists := [][]string{{}}
	frontier := [][]string{{}}

	for range 4 {
		var next [][]string

		for _, list := range frontier {
			for _, letter := range []string{"a", "b", "c"} {
				next = append(next, append(slices.Clone(list), letter))
			}
		}

		lists = append(lists, next...)
		frontier = next
	}

	return lists
}

// setValuedListsStored returns list as Nexus stores it: each entry once, in
// an arbitrary order given by rotate.
func setValuedListsStored(list []string, rotate int) []string {
	stored := slices.Compact(slices.Sorted(slices.Values(list)))
	if len(stored) > 0 {
		rotate %= len(stored)
		stored = append(stored[rotate:], stored[:rotate]...)
	}

	return stored
}

func setValuedListsSameSet(a, b []string) bool {
	return slices.Equal(setValuedListsStored(a, 0), setValuedListsStored(b, 0))
}

func TestProofSetValuedListsConverge(t *testing.T) {
	lists := setValuedLists()

	for _, spec := range lists {
		for rotate := range 3 {
			stored := setValuedListsStored(spec, rotate)

			role := &iamv1alpha1.Role{}
			role.Spec.ForProvider.Name = "r"
			role.Spec.ForProvider.Privileges, role.Spec.ForProvider.Roles = spec, spec
			role.Status.AtProvider = iamv1alpha1.RoleObservation{Name: "r", Privileges: stored, Roles: stored}

			if !IsRoleUpToDate(role) {
				t.Fatalf("Role %v stored as %v: not up to date", spec, stored)
			}

			user := &iamv1alpha1.User{}
			user.Spec.ForProvider.Roles = spec
			user.Status.AtProvider = iamv1alpha1.UserObservation{Roles: stored, Status: "active", Source: "default"}

			if !IsUserUpToDate(user) {
				t.Fatalf("User %v stored as %v: not up to date", spec, stored)
			}
		}

		// Drift: Nexus holds another list. It is reported iff the sets differ.
		for _, held := range lists {
			want := setValuedListsSameSet(spec, held)

			for _, field := range []string{"privileges", "roles"} {
				role := &iamv1alpha1.Role{}
				role.Spec.ForProvider.Name = "r"
				role.Spec.ForProvider.Privileges, role.Spec.ForProvider.Roles = spec, spec
				role.Status.AtProvider = iamv1alpha1.RoleObservation{Name: "r", Privileges: spec, Roles: spec}

				if field == "privileges" {
					role.Status.AtProvider.Privileges = held
				} else {
					role.Status.AtProvider.Roles = held
				}

				if IsRoleUpToDate(role) != want {
					t.Fatalf("Role %s %v, Nexus holds %v: up to date = %t", field, spec, held, !want)
				}
			}

			user := &iamv1alpha1.User{}
			user.Spec.ForProvider.Roles = spec
			user.Status.AtProvider = iamv1alpha1.UserObservation{Roles: held, Status: "active", Source: "default"}

			if IsUserUpToDate(user) != want {
				t.Fatalf("User roles %v, Nexus holds %v: up to date = %t", spec, held, !want)
			}
		}
	}
}
