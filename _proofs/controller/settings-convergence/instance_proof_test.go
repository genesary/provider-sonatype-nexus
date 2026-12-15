//proof:target internal/clients/instance

package instance

import (
	"encoding/json"
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"sigs.k8s.io/randfill"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
)

// convergenceEcho returns what Nexus reports after storing request: the same
// JSON, decoded into the response type.
func convergenceEcho[T any](t *testing.T, request any) *T {
	t.Helper()

	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	echoed := new(T)
	if err := json.Unmarshal(encoded, echoed); err != nil {
		t.Fatalf("%T cannot hold the request %s: %v", echoed, encoded, err)
	}

	return echoed
}

func TestProofInstanceSettingsConverge(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)

	for range 2000 {
		email := &instancev1alpha1.EmailConfiguration{}
		filler.Fill(&email.Spec.ForProvider)

		echoedEmail := convergenceEcho[v395.ApiEmailConfiguration](t, GenerateEmailConfigurationUpdate(&email.Spec.ForProvider, "password"))
		if !IsEmailConfigurationUpToDate(email, echoedEmail) {
			t.Fatalf("EmailConfiguration %+v does not converge", email.Spec.ForProvider)
		}

		iq := &instancev1alpha1.IQServerConfiguration{}
		filler.Fill(&iq.Spec.ForProvider)

		echoedIQ := convergenceEcho[v395.IqConnectionXo](t, GenerateIQServerUpdate(&iq.Spec.ForProvider, "user", "password"))
		if !IsIQServerUpToDate(iq, echoedIQ) {
			t.Fatalf("IQServerConfiguration %+v does not converge", iq.Spec.ForProvider)
		}

		httpClient := &instancev1alpha1.HTTPClient{}
		filler.Fill(&httpClient.Spec.ForProvider)

		var current v395.HttpSettingsXo
		filler.Fill(&current)

		echoedHTTP := convergenceEcho[v395.HttpSettingsXo](t, GenerateHTTPSettingsUpdate(&httpClient.Spec.ForProvider, &current, HTTPProxyPasswords{}))
		if !IsHTTPSettingsUpToDate(httpClient, echoedHTTP) {
			t.Fatalf("HTTPClient %+v does not converge", httpClient.Spec.ForProvider)
		}

		capability := &instancev1alpha1.Capability{}
		filler.Fill(&capability.Spec.ForProvider)

		echoedCapability := convergenceEcho[Capability](t, GenerateCapabilityUpdate(&capability.Spec.ForProvider, "id", map[string]string{"held": "x"}))
		if !IsCapabilityUpToDate(capability, echoedCapability) {
			t.Fatalf("Capability %+v does not converge", capability.Spec.ForProvider)
		}
	}
}
