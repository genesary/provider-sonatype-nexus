package v1alpha1

import (
	"reflect"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// RoleParameters defines the desired state of a Role.
type RoleParameters struct {
	// ID is the unique identifier for the role.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="ID is immutable."
	ID string `json:"id"`

	// Name of the role.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Description of the role.
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`

	// Privileges assigned to this role. Left unset, along with
	// privilegeRefs and privilegeSelector, the privileges of the role are not
	// managed and keep whatever Nexus holds; an empty list removes them all.
	// +kubebuilder:validation:Optional
	Privileges []string `json:"privileges"`

	// PrivilegeRefs resolve privileges from Privilege managed resources in
	// the Role's namespace. Resolved names replace privileges.
	// +kubebuilder:validation:Optional
	PrivilegeRefs []xpv2.Reference `json:"privilegeRefs,omitempty"`

	// PrivilegeSelector selects Privilege managed resources in the Role's
	// namespace to resolve privileges.
	// +kubebuilder:validation:Optional
	PrivilegeSelector *xpv2.Selector `json:"privilegeSelector,omitempty"`

	// Roles are other roles contained by this role. Left unset, along with
	// roleRefs and roleSelector, the contained roles are not managed and keep
	// whatever Nexus holds; an empty list removes them all.
	// +kubebuilder:validation:Optional
	Roles []string `json:"roles"`

	// RoleRefs resolve roles from Role managed resources in the Role's
	// namespace. Resolved IDs replace roles.
	// +kubebuilder:validation:Optional
	RoleRefs []xpv2.Reference `json:"roleRefs,omitempty"`

	// RoleSelector selects Role managed resources in the Role's namespace,
	// other than the Role itself, to resolve roles.
	// +kubebuilder:validation:Optional
	RoleSelector *xpv2.Selector `json:"roleSelector,omitempty"`
}

// RoleObservation is the observed state of a Role.
type RoleObservation struct {
	// Source of the role.
	Source *string `json:"source,omitempty"`

	// ReadOnly indicates if the role is read-only.
	ReadOnly *bool `json:"readOnly,omitempty"`

	// ID is the observed role ID.
	ID string `json:"id,omitempty"`

	// Name is the observed role name.
	Name string `json:"name,omitempty"`

	// Description is the observed role description.
	Description string `json:"description,omitempty"`

	// Privileges are the observed assigned privileges.
	Privileges []string `json:"privileges,omitempty"`

	// Roles are the observed contained roles.
	Roles []string `json:"roles,omitempty"`
}

// RoleSpec defines the desired state of Role.
type RoleSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`

	ForProvider RoleParameters `json:"forProvider"`
}

// RoleStatus defines the observed state of Role.
type RoleStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`

	AtProvider RoleObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,nexus}

// Role is the Schema for the roles API.
type Role struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RoleSpec   `json:"spec"`
	Status RoleStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// RoleList contains a list of Role.
type RoleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Role `json:"items"`
}

// Role type metadata.
var (
	RoleKind             = reflect.TypeFor[Role]().Name()
	RoleGroupKind        = schema.GroupKind{Group: APIGroup, Kind: RoleKind}.String()
	RoleKindAPIVersion   = RoleKind + "." + SchemeGroupVersion.String()
	RoleGroupVersionKind = SchemeGroupVersion.WithKind(RoleKind)
)

// init registers the Role types with the scheme.
func init() {
	SchemeBuilder.Register(&Role{}, &RoleList{})
}
