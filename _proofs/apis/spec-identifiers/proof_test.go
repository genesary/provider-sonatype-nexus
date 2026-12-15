//proof:target internal/controller

package controller

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"
)

func TestProofSpecIdentifiersImmutable(t *testing.T) {
	cases := []struct {
		crd, source, goField, jsonField string
	}{
		{"content.nexus.crossplane.io_cleanuppolicies.yaml", "content/cleanuppolicy/cleanuppolicy.go", "Name", "name"},
		{"content.nexus.crossplane.io_contentselectors.yaml", "content/contentselector/contentselector.go", "Name", "name"},
		{"content.nexus.crossplane.io_repositories.yaml", "content/repository/repository.go", "Name", "name"},
		{"content.nexus.crossplane.io_routingrules.yaml", "content/routingrule/routingrule.go", "Name", "name"},
		{"iam.nexus.crossplane.io_ldaps.yaml", "iam/ldap/ldap.go", "Name", "name"},
		{"iam.nexus.crossplane.io_privileges.yaml", "iam/privilege/privilege.go", "Name", "name"},
		{"iam.nexus.crossplane.io_roles.yaml", "iam/role/role.go", "ID", "id"},
		{"iam.nexus.crossplane.io_users.yaml", "iam/user/user.go", "UserID", "userId"},
		{"instance.nexus.crossplane.io_blobstores.yaml", "instance/blobstore/blobstore.go", "Name", "name"},
		{"instance.nexus.crossplane.io_scripts.yaml", "instance/script/script.go", "Name", "name"},
		{"instance.nexus.crossplane.io_tasks.yaml", "instance/task/task.go", "Name", "name"},
	}

	seeded := 0

	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}

			seeded += strings.Count(string(data), "helpers.WithSpecExternalName(")
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	if seeded != len(cases) {
		t.Fatalf("%d controllers seed their external name from the spec, the table lists %d", seeded, len(cases))
	}

	for _, tc := range cases {
		source, err := os.ReadFile(tc.source)
		if err != nil {
			t.Fatal(err)
		}

		closure := regexp.MustCompile(`WithSpecExternalName\(mgr\.GetClient\(\), func\(cr \*[a-z0-9]+\.\w+\) string \{\s*return cr\.Spec\.ForProvider\.` + tc.goField + `\s*\}`)
		if !closure.Match(source) {
			t.Errorf("%s: external name is not seeded from Spec.ForProvider.%s", tc.source, tc.goField)
		}

		data, err := os.ReadFile(filepath.Join("..", "..", "package", "crds", tc.crd))
		if err != nil {
			t.Fatal(err)
		}

		var crd apiextensionsv1.CustomResourceDefinition
		if err := yaml.Unmarshal(data, &crd); err != nil {
			t.Fatal(err)
		}

		for _, version := range crd.Spec.Versions {
			forProvider := version.Schema.OpenAPIV3Schema.Properties["spec"].Properties["forProvider"]
			if !slices.Contains(forProvider.Required, tc.jsonField) {
				t.Errorf("%s %s: forProvider.%s is not required", tc.crd, version.Name, tc.jsonField)
			}

			immutable := false
			for _, rule := range forProvider.Properties[tc.jsonField].XValidations {
				immutable = immutable || rule.Rule == "self == oldSelf"
			}

			if !immutable {
				t.Errorf("%s %s: forProvider.%s has no self == oldSelf rule", tc.crd, version.Name, tc.jsonField)
			}
		}
	}
}
