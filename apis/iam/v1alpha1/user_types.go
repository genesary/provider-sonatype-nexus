package v1alpha1

import (
	"reflect"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// UserParameters defines the desired state of a User.
type UserParameters struct {
	// UserID is the unique identifier for the user.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="UserID is immutable."
	UserID string `json:"userId"`

	// FirstName of the user.
	// +kubebuilder:validation:Required
	FirstName string `json:"firstName"`

	// LastName of the user.
	// +kubebuilder:validation:Required
	LastName string `json:"lastName"`

	// EmailAddress of the user.
	// +kubebuilder:validation:Required
	EmailAddress string `json:"emailAddress"`

	// Status of the user account.
	// +kubebuilder:validation:Enum=active;locked;disabled;changepassword
	// +kubebuilder:default=active
	// +kubebuilder:validation:Optional
	Status *string `json:"status,omitempty"`

	// Roles assigned to the user. Left unset, along with roleRefs and
	// roleSelector, the roles of the user are not managed and keep whatever
	// Nexus holds; an empty list removes them all.
	// +kubebuilder:validation:Optional
	Roles []string `json:"roles"`

	// RoleRefs resolve roles from Role managed resources in the User's
	// namespace. Resolved IDs replace roles.
	// +kubebuilder:validation:Optional
	RoleRefs []xpv2.Reference `json:"roleRefs,omitempty"`

	// RoleSelector selects Role managed resources in the User's namespace to
	// resolve roles.
	// +kubebuilder:validation:Optional
	RoleSelector *xpv2.Selector `json:"roleSelector,omitempty"`

	// PasswordSecretRef is a reference to a secret with the user password.
	// The secret must be in the same namespace as the User.
	// +kubebuilder:validation:Optional
	PasswordSecretRef *xpv2.LocalSecretKeySelector `json:"passwordSecretRef,omitempty"`

	// Source of the user (default is "default" for local users).
	// +kubebuilder:default="default"
	// +kubebuilder:validation:Optional
	Source *string `json:"source,omitempty"`
}

// UserObservation is the observed state of a User.
type UserObservation struct {
	// ReadOnly indicates if the user is read-only.
	ReadOnly *bool `json:"readOnly,omitempty"`

	// ExternalRoles are roles from external sources.
	ExternalRoles []string `json:"externalRoles,omitempty"`

	// UserID is the observed user ID.
	UserID string `json:"userId,omitempty"`

	// Source is the observed authentication source of the user.
	Source string `json:"source,omitempty"`

	// FirstName is the observed first name.
	FirstName string `json:"firstName,omitempty"`

	// LastName is the observed last name.
	LastName string `json:"lastName,omitempty"`

	// EmailAddress is the observed email address.
	EmailAddress string `json:"emailAddress,omitempty"`

	// Status is the observed account status.
	Status string `json:"status,omitempty"`

	// Roles are the observed assigned roles.
	Roles []string `json:"roles,omitempty"`

	// CredentialsFingerprint identifies the credentials last applied to
	// Nexus, which Nexus never reports back. It changes when a referenced
	// Secret changes or is repointed, which triggers an update.
	CredentialsFingerprint string `json:"credentialsFingerprint,omitempty"`
}

// UserSpec defines the desired state of User.
type UserSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`

	ForProvider UserParameters `json:"forProvider"`
}

// UserStatus defines the observed state of User.
type UserStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`

	AtProvider UserObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,nexus}

// User is the Schema for the users API.
type User struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   UserSpec   `json:"spec"`
	Status UserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// UserList contains a list of User.
type UserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []User `json:"items"`
}

// User type metadata.
var (
	UserKind             = reflect.TypeFor[User]().Name()
	UserGroupKind        = schema.GroupKind{Group: APIGroup, Kind: UserKind}.String()
	UserKindAPIVersion   = UserKind + "." + SchemeGroupVersion.String()
	UserGroupVersionKind = SchemeGroupVersion.WithKind(UserKind)
)

// init registers the User types with the scheme.
func init() {
	SchemeBuilder.Register(&User{}, &UserList{})
}
