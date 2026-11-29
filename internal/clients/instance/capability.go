package instance

import (
	"context"
	"maps"
	"reflect"
	"strings"

	"github.com/pkg/errors"
	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/internal/clients/nexus"
	"github.com/genesary/provider-sonatype-nexus/internal/helpers"
)

// Capability is the Nexus representation of a capability.
type Capability = v395.CapabilityDTO

// ErrCapabilityExists is wrapped by the error Create returns when Nexus
// refuses a capability because it allows only one of its type, or only one
// per identity properties (see CapabilityIdentityProperties).
var ErrCapabilityExists = errors.New("capability of this type already exists")

// onlyOneCapabilityMessage starts the validation message Nexus answers with
// when it refuses another capability of a type that allows only one.
const onlyOneCapabilityMessage = "only one capability of type"

// CapabilityIdentityProperties lists, for the capability types Nexus allows
// several instances of, the properties that identify an instance: Nexus
// refuses a second capability of the type with the same values. Every type
// absent from it allows a single instance.
var CapabilityIdentityProperties = map[string][]string{
	"webhook.repository": {"repository", "url"},
}

// CapabilityClient provides methods for managing Nexus capabilities.
type CapabilityClient interface {
	Create(ctx context.Context, create Capability) (*Capability, error)
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (*Capability, error)
	List(ctx context.Context) ([]Capability, error)
	ListTypes(ctx context.Context) ([]v395.CapabilityTypeDTO, error)
	Update(ctx context.Context, id string, update Capability) error
}

// capabilityClient implements CapabilityClient over the Nexus API.
type capabilityClient struct {
	api *v395.CapabilitiesAPIService
}

// NewCapabilityClient returns a CapabilityClient backed by a live Nexus
// connection.
func NewCapabilityClient(creds nexus.Credentials) (CapabilityClient, error) {
	nc, err := nexus.NewClient(creds)
	if err != nil {
		return nil, err
	}

	return &capabilityClient{api: nc.CapabilitiesAPI}, nil
}

// Create creates a capability and returns it with its server-assigned ID.
// When Nexus refuses it because a capability of the type already exists and
// the type allows only one, the error wraps ErrCapabilityExists.
func (c *capabilityClient) Create(ctx context.Context, create Capability) (*Capability, error) {
	created, resp, err := c.api.CreateCapabilities(ctx).CapabilityDTO(create).Execute()
	if err != nil {
		apiErr := nexus.APIError(resp, err)
		if isOnlyOneCapability(err) {
			return nil, errors.Wrap(ErrCapabilityExists, apiErr.Error())
		}

		return nil, apiErr
	}

	return created, nil
}

// isOnlyOneCapability reports whether err is Nexus refusing another capability
// of a type that allows only one. Nexus answers that with a 500 whose body
// carries the validation message, so the message is the only signal.
func isOnlyOneCapability(err error) bool {
	var apiErr *v395.GenericOpenAPIError
	if !errors.As(err, &apiErr) {
		return false
	}

	return strings.Contains(strings.ToLower(string(apiErr.Body())), onlyOneCapabilityMessage)
}

// IsSameCapabilityInstance reports whether observed is the instance of its
// type that a capability with params would collide with: any capability of a
// single-instance type, or, for the types in CapabilityIdentityProperties,
// one with the same identity property values.
func IsSameCapabilityInstance(params *instancev1alpha1.CapabilityParameters, observed *Capability) bool {
	if observed.GetType() != params.TypeId {
		return false
	}

	observedProps := observed.GetProperties()

	for _, key := range CapabilityIdentityProperties[params.TypeId] {
		if params.Properties[key] != observedProps[key] {
			return false
		}
	}

	return true
}

// Delete deletes the capability with the given ID.
func (c *capabilityClient) Delete(ctx context.Context, id string) error {
	return nexus.APIError(c.api.DeleteCapabilities(ctx, id).Execute())
}

// Get returns the capability with the given ID, or an error wrapping
// nexus.ErrNotFound when there is none. Nexus has no endpoint reading a single
// capability, so it is looked up in the full list.
func (c *capabilityClient) Get(ctx context.Context, capabilityID string) (*Capability, error) {
	capabilities, err := c.List(ctx)
	if err != nil {
		return nil, err
	}

	for i := range capabilities {
		if capabilities[i].GetId() == capabilityID {
			return &capabilities[i], nil
		}
	}

	return nil, errors.Wrapf(nexus.ErrNotFound, "capability %q", capabilityID)
}

// List returns every capability.
func (c *capabilityClient) List(ctx context.Context) ([]Capability, error) {
	capabilities, resp, err := c.api.ListCapabilities(ctx).Execute()
	if err != nil {
		return nil, nexus.APIError(resp, err)
	}

	return capabilities, nil
}

// ListTypes returns every capability type Nexus offers.
func (c *capabilityClient) ListTypes(ctx context.Context) ([]v395.CapabilityTypeDTO, error) {
	types, resp, err := c.api.ListCapabilitiesTypes(ctx).Execute()
	if err != nil {
		return nil, nexus.APIError(resp, err)
	}

	return types, nil
}

// Update updates the capability with the given ID.
func (c *capabilityClient) Update(ctx context.Context, id string, update Capability) error {
	return nexus.APIError(c.api.UpdateCapabilities(ctx, id).CapabilityDTO(update).Execute())
}

// GenerateCapabilityCreate builds a capability creation request from the CR's
// spec.
func GenerateCapabilityCreate(params *instancev1alpha1.CapabilityParameters) Capability {
	return Capability{
		Type:       new(params.TypeId),
		Notes:      new(params.Notes),
		Enabled:    new(params.Enabled),
		Properties: new(cloneProperties(params.Properties)),
	}
}

// GenerateCapabilityUpdate builds a capability update request from the CR's
// spec and the server-assigned ID. Nexus replaces the properties on update,
// and fails on an update without any. Properties the spec leaves unset are
// not managed, so they are copied from currentProperties, the ones Nexus
// holds.
func GenerateCapabilityUpdate(params *instancev1alpha1.CapabilityParameters, id string, currentProperties map[string]string) Capability {
	update := GenerateCapabilityCreate(params)
	update.Id = new(id)
	update.Properties = new(cloneProperties(helpers.MapOr(params.Properties, currentProperties)))

	return update
}

// IsCapabilityUpToDate returns true when the Nexus capability matches the CR
// spec.
func IsCapabilityUpToDate(cr *instancev1alpha1.Capability, observed *Capability) bool {
	params := cr.Spec.ForProvider

	if params.TypeId != observed.GetType() {
		return false
	}

	if params.Enabled != observed.GetEnabled() {
		return false
	}

	if params.Notes != observed.GetNotes() {
		return false
	}

	// Properties the spec leaves unset are not managed.
	desired := params.Properties
	if desired == nil {
		return true
	}

	actual := observed.GetProperties()
	if actual == nil {
		actual = map[string]string{}
	}

	return reflect.DeepEqual(desired, actual)
}

// GenerateCapabilityObservation converts a Nexus capability to an observation.
func GenerateCapabilityObservation(observed *Capability) instancev1alpha1.CapabilityObservation {
	if observed == nil {
		return instancev1alpha1.CapabilityObservation{}
	}

	return instancev1alpha1.CapabilityObservation{
		ID:         observed.GetId(),
		TypeId:     observed.GetType(),
		Enabled:    observed.GetEnabled(),
		Notes:      observed.GetNotes(),
		Properties: maps.Clone(observed.GetProperties()),
	}
}

// cloneProperties returns a copy of src, or an empty map if src is nil.
func cloneProperties(src map[string]string) map[string]string {
	if src == nil {
		return map[string]string{}
	}

	dst := make(map[string]string, len(src))
	maps.Copy(dst, src)

	return dst
}
