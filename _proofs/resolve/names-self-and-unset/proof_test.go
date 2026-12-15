//proof:target apis/internal/resolve

package resolve_test

import (
	"context"
	"slices"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reference"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	crfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/apis/internal/resolve"
)

// selfRole returns a Role labelled team=a, Ready with its own name as
// external name when ready is true.
func selfRole(name string, ready bool) *iamv1alpha1.Role {
	role := &iamv1alpha1.Role{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "ns", Labels: map[string]string{"team": "a"}}}
	if ready {
		meta.SetExternalName(role, "nx-"+name)
		role.SetConditions(xpv2.Available())
	}

	return role
}

func TestProofNamesSelfAndUnset(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = iamv1alpha1.AddToScheme(scheme)

	to := reference.To{Managed: &iamv1alpha1.Role{}, List: &iamv1alpha1.RoleList{}}
	ctx := context.Background()

	for _, selfReady := range []bool{false, true} {
		self := selfRole("self", selfReady)
		kube := crfake.NewClientBuilder().WithScheme(scheme).WithObjects(self, selfRole("b", true), selfRole("c", true)).Build()
		resolver := reference.NewAPIResolver(kube, self)

		// N1.
		var unsetValues []string

		var unsetRefs []xpv2.Reference
		if err := resolve.Names(ctx, resolver, "ns", "self", "roles", to, &unsetValues, &unsetRefs, nil); err != nil || unsetValues != nil || unsetRefs != nil {
			t.Fatalf("N1: values=%v refs=%v err=%v", unsetValues, unsetRefs, err)
		}

		// N2.
		var (
			values []string
			refs   []xpv2.Reference
		)

		selector := &xpv2.Selector{MatchLabels: map[string]string{"team": "a"}}
		if err := resolve.Names(ctx, resolver, "ns", "self", "roles", to, &values, &refs, selector); err != nil {
			t.Fatalf("N2 (self ready %v): %v", selfReady, err)
		}

		slices.Sort(values)

		if !slices.Equal(values, []string{"nx-b", "nx-c"}) {
			t.Fatalf("N2 (self ready %v): values = %v", selfReady, values)
		}

		for _, ref := range refs {
			if ref.Name == "self" {
				t.Fatalf("N2 (self ready %v): refs hold self", selfReady)
			}
		}

		// N3.
		stored := []string{"kept"}
		storedRefs := []xpv2.Reference{{Name: "b"}}

		if err := resolve.Names(ctx, resolver, "ns", "self", "roles", to, &stored, &storedRefs, selector); err != nil ||
			!slices.Equal(stored, []string{"kept"}) || len(storedRefs) != 1 {
			t.Fatalf("N3: values=%v refs=%v err=%v", stored, storedRefs, err)
		}
	}
}
