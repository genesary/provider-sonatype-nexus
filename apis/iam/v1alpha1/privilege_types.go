package v1alpha1

import (
	"reflect"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// PrivilegeParameters defines the desired state of a Privilege.
type PrivilegeParameters struct {
	// Name of the privilege.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Name is immutable."
	Name string `json:"name"`

	// Description of the privilege.
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`

	// Type of the privilege.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=application;repository-view;repository-admin;repository-content-selector;script;wildcard
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Type is immutable."
	Type string `json:"type"`

	// Actions allowed by this privilege.
	// For application: READ, EDIT, ADD, DELETE, ALL
	// For repository-view: BROWSE, READ, EDIT, ADD, DELETE, ALL
	// For repository-admin: BROWSE, READ, EDIT, ADD, DELETE, ALL
	// For repository-content-selector: BROWSE, READ, EDIT, ADD, DELETE, ALL
	// For script: READ, BROWSE, RUN, EDIT, ADD, DELETE, ALL
	// Nexus requires at least one action for every type but wildcard, which
	// has none and ignores this field. Left unset, the actions of an existing
	// privilege are not managed and keep whatever Nexus holds.
	// +kubebuilder:validation:Optional
	Actions []string `json:"actions"`

	// Domain for application type privilege.
	// +kubebuilder:validation:Optional
	Domain *string `json:"domain,omitempty"`

	// Format for repository type privileges (e.g., maven2, npm, docker).
	// +kubebuilder:validation:Optional
	Format *string `json:"format,omitempty"`

	// Repository name for repository type privileges.
	// Use * for all repositories.
	// +kubebuilder:validation:Optional
	Repository *string `json:"repository,omitempty"`

	// RepositoryRef resolves repository from a Repository managed resource
	// in the Privilege's namespace.
	// +kubebuilder:validation:Optional
	RepositoryRef *xpv2.Reference `json:"repositoryRef,omitempty"`

	// RepositorySelector selects a Repository managed resource in the
	// Privilege's namespace to resolve repository.
	// +kubebuilder:validation:Optional
	RepositorySelector *xpv2.Selector `json:"repositorySelector,omitempty"`

	// ContentSelector name for repository-content-selector type privilege.
	// +kubebuilder:validation:Optional
	ContentSelector *string `json:"contentSelector,omitempty"`

	// ContentSelectorRef resolves contentSelector from a ContentSelector
	// managed resource in the Privilege's namespace.
	// +kubebuilder:validation:Optional
	ContentSelectorRef *xpv2.Reference `json:"contentSelectorRef,omitempty"`

	// ContentSelectorSelector selects a ContentSelector managed resource in
	// the Privilege's namespace to resolve contentSelector.
	// +kubebuilder:validation:Optional
	ContentSelectorSelector *xpv2.Selector `json:"contentSelectorSelector,omitempty"`

	// ScriptName for script type privilege.
	// +kubebuilder:validation:Optional
	ScriptName *string `json:"scriptName,omitempty"`

	// Pattern for wildcard type privilege.
	// +kubebuilder:validation:Optional
	Pattern *string `json:"pattern,omitempty"`
}

// PrivilegeObservation represents the observed state of a Privilege.
type PrivilegeObservation struct {
	// ReadOnly indicates if the privilege is read-only (built-in).
	ReadOnly *bool `json:"readOnly,omitempty"`
	// Name is the observed privilege name.
	Name string `json:"name,omitempty"`
	// Type is the observed privilege type.
	Type string `json:"type,omitempty"`
	// Description is the observed privilege description.
	Description string `json:"description,omitempty"`
	// Actions are the observed allowed actions.
	Actions []string `json:"actions,omitempty"`
	// Domain is the observed domain of an application privilege.
	Domain string `json:"domain,omitempty"`
	// Format is the observed format of a repository privilege.
	Format string `json:"format,omitempty"`
	// Repository is the observed repository of a repository privilege.
	Repository string `json:"repository,omitempty"`
	// ContentSelector is the observed content selector of a
	// repository-content-selector privilege.
	ContentSelector string `json:"contentSelector,omitempty"`
	// ScriptName is the observed script name of a script privilege.
	ScriptName string `json:"scriptName,omitempty"`
	// Pattern is the observed pattern of a wildcard privilege.
	Pattern string `json:"pattern,omitempty"`
}

// PrivilegeSpec defines the desired state of Privilege.
type PrivilegeSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`

	ForProvider PrivilegeParameters `json:"forProvider"`
}

// PrivilegeStatus defines the observed state of Privilege.
type PrivilegeStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`

	AtProvider PrivilegeObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="TYPE",type="string",JSONPath=".spec.forProvider.type"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,nexus}

// Privilege is the Schema for the privileges API.
type Privilege struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PrivilegeSpec   `json:"spec"`
	Status PrivilegeStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PrivilegeList contains a list of Privilege.
type PrivilegeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Privilege `json:"items"`
}

// Privilege type metadata.
var (
	PrivilegeKind             = reflect.TypeFor[Privilege]().Name()
	PrivilegeGroupKind        = schema.GroupKind{Group: APIGroup, Kind: PrivilegeKind}.String()
	PrivilegeKindAPIVersion   = PrivilegeKind + "." + SchemeGroupVersion.String()
	PrivilegeGroupVersionKind = SchemeGroupVersion.WithKind(PrivilegeKind)
)

// init registers the Privilege types with the scheme.
func init() {
	SchemeBuilder.Register(&Privilege{}, &PrivilegeList{})
}
