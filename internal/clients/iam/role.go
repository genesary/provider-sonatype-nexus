package iam

import (
	"context"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"k8s.io/utils/ptr"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/internal/clients/nexus"
	"github.com/genesary/provider-sonatype-nexus/internal/helpers"
)

// RoleClient manages Nexus roles.
type RoleClient interface {
	Get(ctx context.Context, id string) (*v395.RoleXOResponse, error)
	Create(ctx context.Context, role v395.RoleXORequest) error
	Update(ctx context.Context, id string, role v395.RoleXORequest) error
	Delete(ctx context.Context, id string) error
}

// roleClient implements RoleClient over the Nexus API.
type roleClient struct {
	api *v395.SecurityManagementRolesAPIService
}

// NewRoleClient returns a new RoleClient.
func NewRoleClient(creds nexus.Credentials) (RoleClient, error) {
	nc, err := nexus.NewClient(creds)
	if err != nil {
		return nil, err
	}

	return &roleClient{api: nc.SecurityManagementRolesAPI}, nil
}

// Get returns the role with the given ID.
func (c *roleClient) Get(ctx context.Context, id string) (*v395.RoleXOResponse, error) {
	role, resp, err := c.api.GetSecurityRoles(ctx, id).Execute()
	if err != nil {
		return nil, nexus.APIError(resp, err)
	}

	return role, nil
}

// Create creates a role.
func (c *roleClient) Create(ctx context.Context, role v395.RoleXORequest) error {
	_, resp, err := c.api.CreateSecurityRoles(ctx).RoleXORequest(role).Execute()

	return nexus.APIError(resp, err)
}

// Update updates the role with the given ID.
func (c *roleClient) Update(ctx context.Context, id string, role v395.RoleXORequest) error {
	return nexus.APIError(c.api.UpdateSecurityRoles(ctx, id).RoleXORequest(role).Execute())
}

// Delete deletes the role with the given ID.
func (c *roleClient) Delete(ctx context.Context, id string) error {
	return nexus.APIError(c.api.DeleteSecurityRoles(ctx, id).Execute())
}

// GenerateRole converts a Role CR to the Nexus API type.
//
// Nexus replaces the privileges and roles of a role on update, clearing the
// ones the request leaves out. Privileges and roles the spec leaves unset are
// not managed, so they are copied from current, the role Nexus holds, when
// there is one. The ones the spec sets are submitted as they are, empty
// included, so that removing every entry from the spec removes it from Nexus
// too.
func GenerateRole(roleRes *iamv1alpha1.Role, current *iamv1alpha1.RoleObservation) v395.RoleXORequest {
	spec := roleRes.Spec.ForProvider

	if current == nil {
		current = &iamv1alpha1.RoleObservation{}
	}

	return v395.RoleXORequest{
		Id:          spec.ID,
		Name:        spec.Name,
		Description: new(ptr.Deref(spec.Description, "")),
		Privileges:  helpers.SliceOr(spec.Privileges, current.Privileges),
		Roles:       helpers.SliceOr(spec.Roles, current.Roles),
	}
}

// GenerateRoleObservation returns the observed Role state.
func GenerateRoleObservation(observed *v395.RoleXOResponse) iamv1alpha1.RoleObservation {
	if observed == nil {
		return iamv1alpha1.RoleObservation{}
	}

	return iamv1alpha1.RoleObservation{
		ID:          observed.GetId(),
		Name:        observed.GetName(),
		Description: observed.GetDescription(),
		Privileges:  observed.Privileges,
		Roles:       observed.Roles,
		Source:      observed.Source,
		ReadOnly:    observed.ReadOnly,
	}
}

// IsRoleUpToDate reports whether the CR spec matches the observed Role.
func IsRoleUpToDate(roleRes *iamv1alpha1.Role) bool {
	obs := roleRes.Status.AtProvider

	if roleRes.Spec.ForProvider.Name != obs.Name {
		return false
	}

	// GenerateRole submits an empty description when the spec sets none, and
	// Nexus stores it verbatim, so dropping the description is drift.
	if ptr.Deref(roleRes.Spec.ForProvider.Description, "") != obs.Description {
		return false
	}

	// Privileges and roles are compared as sets. Those the spec leaves unset
	// are not managed.
	privileges := roleRes.Spec.ForProvider.Privileges
	if privileges != nil && !helpers.AreSlicesEqualDeDuped(privileges, obs.Privileges) {
		return false
	}

	roles := roleRes.Spec.ForProvider.Roles
	if roles != nil && !helpers.AreSlicesEqualDeDuped(roles, obs.Roles) {
		return false
	}

	return true
}
