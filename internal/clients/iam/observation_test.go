package iam

import (
	"slices"
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
)

// newUserCR returns a User CR whose observation matches the given Nexus user.
func newUserCR(observed *v395.ApiUser) *iamv1alpha1.User {
	cr := &iamv1alpha1.User{}
	cr.Spec.ForProvider = iamv1alpha1.UserParameters{
		UserID:       observed.UserId,
		FirstName:    observed.GetFirstName(),
		LastName:     observed.GetLastName(),
		EmailAddress: observed.GetEmailAddress(),
		Roles:        observed.Roles,
	}
	cr.Status.AtProvider = GenerateUserObservation(observed)

	return cr
}

// TestGenerateUserObservation_IdentityFields tests that the user ID and the
// authentication source reach the observation.
func TestGenerateUserObservation_IdentityFields(t *testing.T) {
	t.Parallel()

	obs := GenerateUserObservation(&v395.ApiUser{
		UserId: "alice",
		Source: "LDAP",
		Status: "active",
	})

	if obs.UserID != "alice" || obs.Source != "LDAP" {
		t.Errorf("observation = %+v, want userID alice from source LDAP", obs)
	}
}

// TestIsUserUpToDate_UnsetStatusUsesDefault tests that an unset status is
// compared against the default GenerateUser submits, rather than ignored.
func TestIsUserUpToDate_UnsetStatusUsesDefault(t *testing.T) {
	t.Parallel()

	cr := newUserCR(&v395.ApiUser{UserId: "alice", Status: "active", Source: "default"})
	if !IsUserUpToDate(cr) {
		t.Fatal("IsUserUpToDate() = false, want true for a user in the default state")
	}

	cr.Status.AtProvider.Status = "disabled"

	if IsUserUpToDate(cr) {
		t.Error("IsUserUpToDate() = true, want false for a user disabled out of band")
	}
}

// TestIsUserUpToDate_SourceDrift tests that a user whose authentication source
// no longer matches the spec is reported as drift.
func TestIsUserUpToDate_SourceDrift(t *testing.T) {
	t.Parallel()

	cr := newUserCR(&v395.ApiUser{UserId: "alice", Status: "active", Source: "default"})
	cr.Spec.ForProvider.Source = new("LDAP")

	if IsUserUpToDate(cr) {
		t.Error("IsUserUpToDate() = true, want false for a differing source")
	}
}

// TestGenerateRoleObservation_ID tests that the role ID reaches the
// observation.
func TestGenerateRoleObservation_ID(t *testing.T) {
	t.Parallel()

	obs := GenerateRoleObservation(&v395.RoleXOResponse{Id: new("nx-admin"), Name: new("admin")})
	if obs.ID != "nx-admin" {
		t.Errorf("ID = %q, want nx-admin", obs.ID)
	}
}

// TestIsRoleUpToDate_DescriptionDropped tests that removing the description
// from the spec is reported as drift: GenerateRole submits an empty one, which
// is how Nexus is told to clear it.
func TestIsRoleUpToDate_DescriptionDropped(t *testing.T) {
	t.Parallel()

	cr := &iamv1alpha1.Role{}
	cr.Spec.ForProvider = iamv1alpha1.RoleParameters{ID: "nx-admin", Name: "admin"}
	cr.Status.AtProvider = GenerateRoleObservation(&v395.RoleXOResponse{
		Id:          new("nx-admin"),
		Name:        new("admin"),
		Description: new("leftover"),
	})

	if IsRoleUpToDate(cr) {
		t.Error("IsRoleUpToDate() = true, want false when the description was dropped")
	}
}

// TestRoleUnsetListsAreNotManaged tests that privileges and roles the spec
// leaves unset are neither compared nor cleared: Nexus replaces both lists on
// update, so an update carries the ones it holds. Empty lists are managed.
func TestRoleUnsetListsAreNotManaged(t *testing.T) {
	t.Parallel()

	cr := &iamv1alpha1.Role{}
	cr.Spec.ForProvider = iamv1alpha1.RoleParameters{ID: "dev", Name: "dev", Description: new("")}
	cr.Status.AtProvider = GenerateRoleObservation(&v395.RoleXOResponse{
		Id:         new("dev"),
		Name:       new("dev"),
		Privileges: []string{"nx-all"},
		Roles:      []string{"nx-anonymous"},
	})

	if !IsRoleUpToDate(cr) {
		t.Error("IsRoleUpToDate() = false, want true when the spec leaves the lists unset")
	}

	update := GenerateRole(cr, &cr.Status.AtProvider)
	if !slices.Equal(update.Privileges, []string{"nx-all"}) || !slices.Equal(update.Roles, []string{"nx-anonymous"}) {
		t.Errorf("GenerateRole() = %+v, want the observed privileges and roles kept", update)
	}

	if create := GenerateRole(cr, nil); create.Privileges != nil || create.Roles != nil {
		t.Errorf("GenerateRole() = %+v, want no lists on creation", create)
	}

	cr.Spec.ForProvider.Privileges = []string{}

	if IsRoleUpToDate(cr) {
		t.Error("IsRoleUpToDate() = true, want false when the spec empties the privileges")
	}

	update = GenerateRole(cr, &cr.Status.AtProvider)
	if update.Privileges == nil || len(update.Privileges) != 0 {
		t.Errorf("GenerateRole() privileges = %#v, want an empty list", update.Privileges)
	}
}

// TestUserUnsetRolesAreNotManaged tests that roles the spec leaves unset are
// neither compared nor cleared, since Nexus replaces them on update.
func TestUserUnsetRolesAreNotManaged(t *testing.T) {
	t.Parallel()

	cr := newUserCR(&v395.ApiUser{UserId: "alice", Status: "active", Source: "default", Roles: []string{"nx-admin"}})
	cr.Spec.ForProvider.Roles = nil

	if !IsUserUpToDate(cr) {
		t.Error("IsUserUpToDate() = false, want true when the spec leaves the roles unset")
	}

	if got := GenerateUserUpdate(cr).Roles; !slices.Equal(got, []string{"nx-admin"}) {
		t.Errorf("GenerateUserUpdate() roles = %v, want the observed [nx-admin]", got)
	}

	cr.Spec.ForProvider.Roles = []string{}

	if IsUserUpToDate(cr) {
		t.Error("IsUserUpToDate() = true, want false when the spec empties the roles")
	}

	if got := GenerateUserUpdate(cr).Roles; got == nil || len(got) != 0 {
		t.Errorf("GenerateUserUpdate() roles = %#v, want an empty list", got)
	}
}

// TestIsUserTokenConfigUpToDate_UnsetOptionalsAreFalse tests that an optional
// setting removed from the spec is reported as drift: the Nexus payload
// carries every setting on every write, so an unset one submits false.
func TestIsUserTokenConfigUpToDate_UnsetOptionalsAreFalse(t *testing.T) {
	t.Parallel()

	cr := &iamv1alpha1.UserTokenConfiguration{}
	cr.Spec.ForProvider = iamv1alpha1.UserTokenConfigurationParameters{Enabled: true}
	cr.Status.AtProvider = GenerateUserTokenConfigObservation(&v395.UserTokensApiModel{
		Enabled:        new(true),
		ProtectContent: new(true),
	})

	if IsUserTokenConfigUpToDate(cr) {
		t.Error("IsUserTokenConfigUpToDate() = true, want false when protectContent was dropped")
	}

	cr.Status.AtProvider.ProtectContent = false

	if !IsUserTokenConfigUpToDate(cr) {
		t.Error("IsUserTokenConfigUpToDate() = false, want true once the setting is off")
	}
}

// TestIsUserTokenConfigUpToDate_ExpirationDaysDropped tests that an expiration
// removed from the spec is reported as drift.
func TestIsUserTokenConfigUpToDate_ExpirationDaysDropped(t *testing.T) {
	t.Parallel()

	cr := &iamv1alpha1.UserTokenConfiguration{}
	cr.Spec.ForProvider = iamv1alpha1.UserTokenConfigurationParameters{
		Enabled:           true,
		ExpirationEnabled: new(true),
	}
	cr.Status.AtProvider = GenerateUserTokenConfigObservation(&v395.UserTokensApiModel{
		Enabled:           new(true),
		ExpirationEnabled: new(true),
		ExpirationDays:    new(int32(30)),
	})

	if IsUserTokenConfigUpToDate(cr) {
		t.Error("IsUserTokenConfigUpToDate() = true, want false when expirationDays was dropped")
	}
}

// TestIsRoleUpToDate_ListsComparedAsSets tests that repeated privileges and
// roles, which Nexus stores once, are not reported as drift, while a missing
// one is.
func TestIsRoleUpToDate_ListsComparedAsSets(t *testing.T) {
	t.Parallel()

	cr := &iamv1alpha1.Role{}
	cr.Spec.ForProvider = iamv1alpha1.RoleParameters{
		ID: "dev", Name: "dev", Description: new(""),
		Privileges: []string{"nx-healthcheck-read", "nx-healthcheck-read"},
		Roles:      []string{"nx-anonymous", "nx-anonymous"},
	}
	cr.Status.AtProvider = GenerateRoleObservation(&v395.RoleXOResponse{
		Id:         new("dev"),
		Name:       new("dev"),
		Privileges: []string{"nx-healthcheck-read"},
		Roles:      []string{"nx-anonymous"},
	})

	if !IsRoleUpToDate(cr) {
		t.Fatal("IsRoleUpToDate() = false, want true when Nexus stored the repeated entries once")
	}

	cr.Spec.ForProvider.Privileges = append(cr.Spec.ForProvider.Privileges, "nx-metrics-all")

	if IsRoleUpToDate(cr) {
		t.Error("IsRoleUpToDate() = true, want false for a missing privilege")
	}
}

// TestIsUserUpToDate_RolesComparedAsSet tests that repeated roles, which
// Nexus stores once, are not reported as drift, while a missing one is.
func TestIsUserUpToDate_RolesComparedAsSet(t *testing.T) {
	t.Parallel()

	cr := newUserCR(&v395.ApiUser{UserId: "alice", Status: "active", Source: "default", Roles: []string{"nx-anonymous"}})
	cr.Spec.ForProvider.Roles = []string{"nx-anonymous", "nx-anonymous"}

	if !IsUserUpToDate(cr) {
		t.Fatal("IsUserUpToDate() = false, want true when Nexus stored the repeated role once")
	}

	cr.Spec.ForProvider.Roles = append(cr.Spec.ForProvider.Roles, "nx-admin")

	if IsUserUpToDate(cr) {
		t.Error("IsUserUpToDate() = true, want false for a missing role")
	}
}
