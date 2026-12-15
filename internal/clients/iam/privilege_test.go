package iam

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"k8s.io/utils/ptr"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/internal/clients/nexus"
)

// newPrivilegeCR returns a Privilege CR of the given type whose observation
// already matches its spec.
func newPrivilegeCR(privType string, mutate func(*iamv1alpha1.PrivilegeParameters)) *iamv1alpha1.Privilege {
	cr := &iamv1alpha1.Privilege{}
	cr.Spec.ForProvider = iamv1alpha1.PrivilegeParameters{
		Name:        "priv",
		Type:        privType,
		Description: new("a privilege"),
		Actions:     []string{"READ", "BROWSE"},
	}

	mutate(&cr.Spec.ForProvider)

	spec := cr.Spec.ForProvider
	cr.Status.AtProvider = GeneratePrivilegeObservation(&Privilege{
		Name:            spec.Name,
		Type:            spec.Type,
		Description:     new(ptr.Deref(spec.Description, "")),
		Actions:         spec.Actions,
		Domain:          new(ptr.Deref(spec.Domain, "")),
		Format:          new(ptr.Deref(spec.Format, "")),
		Repository:      new(ptr.Deref(spec.Repository, "")),
		ContentSelector: new(ptr.Deref(spec.ContentSelector, "")),
		ScriptName:      new(ptr.Deref(spec.ScriptName, "")),
		Pattern:         new(ptr.Deref(spec.Pattern, "")),
	})

	return cr
}

// TestGeneratePrivilegeObservation_Nil tests that a nil privilege produces an
// empty observation.
func TestGeneratePrivilegeObservation_Nil(t *testing.T) {
	t.Parallel()

	obs := GeneratePrivilegeObservation(nil)
	if obs.ReadOnly != nil || obs.Name != "" || obs.Actions != nil {
		t.Errorf("GeneratePrivilegeObservation(nil) = %+v, want the zero observation", obs)
	}
}

// TestGeneratePrivilegeObservation_TypeSpecificFields tests that the type
// specific fields Nexus reports reach the observation.
func TestGeneratePrivilegeObservation_TypeSpecificFields(t *testing.T) {
	t.Parallel()

	obs := GeneratePrivilegeObservation(&Privilege{
		Name:            "priv",
		Type:            "repository-content-selector",
		Description:     new("a privilege"),
		Actions:         []string{"READ"},
		Format:          new("maven2"),
		Repository:      new("maven-central"),
		ContentSelector: new("selector"),
		ReadOnly:        new(true),
	})

	if obs.Name != "priv" || obs.Type != "repository-content-selector" {
		t.Errorf("identity = %q/%q, want priv/repository-content-selector", obs.Name, obs.Type)
	}

	if obs.Format != "maven2" || obs.Repository != "maven-central" || obs.ContentSelector != "selector" {
		t.Errorf("type specific fields = %+v, want maven2/maven-central/selector", obs)
	}

	if obs.ReadOnly == nil || !*obs.ReadOnly {
		t.Errorf("ReadOnly = %v, want true", obs.ReadOnly)
	}
}

// TestIsPrivilegeUpToDate_TypeSpecificDrift tests that a change to a field the
// privilege type carries is reported as drift. Only the description and the
// actions were compared before the observation carried these fields.
func TestIsPrivilegeUpToDate_TypeSpecificDrift(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		privType string
		mutate   func(*iamv1alpha1.PrivilegeParameters)
		drift    func(*iamv1alpha1.PrivilegeObservation)
	}{
		"ApplicationDomain": {
			privType: privilegeTypeApplication,
			mutate:   func(p *iamv1alpha1.PrivilegeParameters) { p.Domain = new("users") },
			drift:    func(o *iamv1alpha1.PrivilegeObservation) { o.Domain = "roles" },
		},
		"RepositoryViewRepository": {
			privType: privilegeTypeRepoView,
			mutate: func(p *iamv1alpha1.PrivilegeParameters) {
				p.Format = new("maven2")
				p.Repository = new("maven-central")
			},
			drift: func(o *iamv1alpha1.PrivilegeObservation) { o.Repository = "maven-releases" },
		},
		"RepositoryAdminFormat": {
			privType: privilegeTypeRepoAdmin,
			mutate: func(p *iamv1alpha1.PrivilegeParameters) {
				p.Format = new("maven2")
				p.Repository = new("maven-central")
			},
			drift: func(o *iamv1alpha1.PrivilegeObservation) { o.Format = "npm" },
		},
		"ContentSelector": {
			privType: privilegeTypeRepoContentSelector,
			mutate: func(p *iamv1alpha1.PrivilegeParameters) {
				p.Format = new("maven2")
				p.Repository = new("maven-central")
				p.ContentSelector = new("selector")
			},
			drift: func(o *iamv1alpha1.PrivilegeObservation) { o.ContentSelector = "other" },
		},
		"ScriptName": {
			privType: privilegeTypeScript,
			mutate:   func(p *iamv1alpha1.PrivilegeParameters) { p.ScriptName = new("script") },
			drift:    func(o *iamv1alpha1.PrivilegeObservation) { o.ScriptName = "other" },
		},
		"WildcardPattern": {
			privType: privilegeTypeWildcard,
			mutate:   func(p *iamv1alpha1.PrivilegeParameters) { p.Pattern = new("nexus:*") },
			drift:    func(o *iamv1alpha1.PrivilegeObservation) { o.Pattern = "nexus:repository-view:*" },
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cr := newPrivilegeCR(tt.privType, tt.mutate)
			if !IsPrivilegeUpToDate(cr) {
				t.Fatal("IsPrivilegeUpToDate() = false, want true before the drift")
			}

			tt.drift(&cr.Status.AtProvider)

			if IsPrivilegeUpToDate(cr) {
				t.Error("IsPrivilegeUpToDate() = true, want false after the drift")
			}
		})
	}
}

// TestIsPrivilegeUpToDate_OtherTypesFieldsIgnored tests that a field belonging
// to another privilege type is not compared: the payload builders never submit
// it, so Nexus reports it empty.
func TestIsPrivilegeUpToDate_OtherTypesFieldsIgnored(t *testing.T) {
	t.Parallel()

	cr := newPrivilegeCR(privilegeTypeWildcard, func(p *iamv1alpha1.PrivilegeParameters) {
		p.Pattern = new("nexus:*")
		p.Repository = new("maven-central")
	})

	if !IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = false, want true for a field the type does not carry")
	}
}

// TestIsPrivilegeUpToDate_TypeDrift tests that a privilege whose type no
// longer matches the spec is reported as drift.
func TestIsPrivilegeUpToDate_TypeDrift(t *testing.T) {
	t.Parallel()

	cr := newPrivilegeCR(privilegeTypeScript, func(p *iamv1alpha1.PrivilegeParameters) {
		p.ScriptName = new("script")
	})
	cr.Status.AtProvider.Type = privilegeTypeWildcard

	if IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = true, want false when the privilege type differs")
	}
}

// TestIsPrivilegeUpToDate_DescriptionDropped tests that removing the
// description from the spec is reported as drift.
func TestIsPrivilegeUpToDate_DescriptionDropped(t *testing.T) {
	t.Parallel()

	cr := newPrivilegeCR(privilegeTypeWildcard, func(p *iamv1alpha1.PrivilegeParameters) {
		p.Pattern = new("nexus:*")
	})
	cr.Spec.ForProvider.Description = nil

	if IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = true, want false when the description was dropped")
	}
}

// TestPrivilegeUnsetActionsAreNotManaged tests that actions the spec leaves
// unset are not compared, and that an update carries the observed ones:
// Nexus replaces the actions on update, and rejects an update without any.
func TestPrivilegeUnsetActionsAreNotManaged(t *testing.T) {
	t.Parallel()

	cr := newPrivilegeCR(privilegeTypeApplication, func(p *iamv1alpha1.PrivilegeParameters) {
		p.Domain = new("blobstores")
	})
	cr.Spec.ForProvider.Actions = nil

	if !IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = false, want true when the spec leaves the actions unset")
	}

	var sent struct {
		Actions []string `json:"actions"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sent)

		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	client, err := NewPrivilegeClient(nexus.Credentials{URL: server.URL, Username: "admin", Password: "password"})
	if err != nil {
		t.Fatalf("NewPrivilegeClient() error = %v", err)
	}

	err = client.Update(context.Background(), "priv", cr)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if !slices.Equal(sent.Actions, []string{"READ", "BROWSE"}) {
		t.Errorf("Update() actions = %v, want the observed [READ BROWSE]", sent.Actions)
	}

	cr.Spec.ForProvider.Actions = []string{"READ"}

	if IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = true, want false when the spec sets other actions")
	}
}

// TestIsPrivilegeUpToDate_WildcardActionsIgnored tests that the actions of a
// wildcard privilege, which Nexus neither takes nor reports, are not compared.
func TestIsPrivilegeUpToDate_WildcardActionsIgnored(t *testing.T) {
	t.Parallel()

	cr := newPrivilegeCR(privilegeTypeWildcard, func(p *iamv1alpha1.PrivilegeParameters) {
		p.Pattern = new("nexus:*")
	})
	cr.Status.AtProvider.Actions = nil

	if !IsPrivilegeUpToDate(cr) {
		t.Error("IsPrivilegeUpToDate() = false, want true for a wildcard privilege Nexus reports without actions")
	}
}
