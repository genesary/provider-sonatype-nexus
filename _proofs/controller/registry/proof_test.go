//proof:target internal/controller

package controller

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"

	"github.com/genesary/provider-sonatype-nexus/apis"
	"github.com/genesary/provider-sonatype-nexus/internal/controller/crdgate"
)

// registryCRDs loads the CRDs of package/crds, keyed by group and kind.
func registryCRDs(t *testing.T) map[schema.GroupKind]apiextensionsv1.CustomResourceDefinition {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "package", "crds", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("cannot list CRDs: %v", err)
	}

	crds := map[schema.GroupKind]apiextensionsv1.CustomResourceDefinition{}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		var crd apiextensionsv1.CustomResourceDefinition
		if err := yaml.Unmarshal(data, &crd); err != nil {
			t.Fatalf("%s: %v", file, err)
		}

		crds[schema.GroupKind{Group: crd.Spec.Group, Kind: crd.Spec.Names.Kind}] = crd
	}

	return crds
}

func TestProofEveryManagedKindHasOneController(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	managed := map[schema.GroupVersionKind]bool{}

	for gvk := range scheme.AllKnownTypes() {
		obj, err := scheme.New(gvk)
		if err != nil {
			t.Fatal(err)
		}

		if _, ok := obj.(resource.Managed); ok {
			managed[gvk] = true
		}
	}

	seen := map[schema.GroupVersionKind]int{}
	for _, kind := range managedKinds() {
		seen[kind]++

		if !managed[kind] {
			t.Errorf("controller registered for %s, which is not a managed kind", kind)
		}
	}

	for kind := range managed {
		if seen[kind] != 1 {
			t.Errorf("%s has %d controllers, want 1", kind, seen[kind])
		}
	}
}

func TestProofGateWatchesTheKindsCRD(t *testing.T) {
	crds := registryCRDs(t)

	for _, gvk := range managedKinds() {
		crd, found := crds[gvk.GroupKind()]
		if !found {
			t.Errorf("no CRD in package/crds defines %s", gvk.GroupKind())

			continue
		}

		if got := crdgate.CRDName(gvk); got != crd.Name {
			t.Errorf("CRDName(%s) = %q, but the CRD is named %q", gvk, got, crd.Name)
		}

		served := false
		for _, version := range crd.Spec.Versions {
			served = served || (version.Name == gvk.Version && version.Served)
		}

		if !served {
			t.Errorf("CRD %s does not serve %s", crd.Name, gvk.Version)
		}
	}
}
