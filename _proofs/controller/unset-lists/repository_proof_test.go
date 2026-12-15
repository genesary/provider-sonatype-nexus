//proof:target internal/controller/content/repository

package repository

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	repositoryv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/content/v1alpha1"
)

// unsetListsPath returns the string list at the dotted path of a JSON
// object, and whether it is present and not null.
func unsetListsPath(fields map[string]any, path ...string) ([]string, bool) {
	var current any = fields
	for _, key := range path {
		object, _ := current.(map[string]any)
		current = object[key]
	}

	array, isArray := current.([]any)
	if !isArray {
		return nil, false
	}

	out := []string{}
	for _, item := range array {
		out = append(out, item.(string))
	}

	return out, true
}

func TestProofRepositoryUnsetLists(t *testing.T) {
	observed := repositoryv1alpha1.RepositoryObservation{
		CleanupPolicyNames:       []string{"held-policy"},
		MemberNames:              []string{"held-member"},
		ForeignLayerUrlWhitelist: []string{"held-url"},
	}

	cases := []struct {
		format, repoType string
		path             []string
		set              func(*repositoryv1alpha1.RepositoryParameters, []string)
		held             []string
	}{
		{"raw", "hosted", []string{"cleanup", "policyNames"}, func(p *repositoryv1alpha1.RepositoryParameters, v []string) {
			p.Cleanup = &repositoryv1alpha1.RepositoryCleanup{PolicyNames: v}
		}, observed.CleanupPolicyNames},
		{"raw", "group", []string{"group", "memberNames"}, func(p *repositoryv1alpha1.RepositoryParameters, v []string) {
			p.Group = &repositoryv1alpha1.GroupConfig{MemberNames: v}
		}, observed.MemberNames},
		{"docker", "proxy", []string{"dockerProxy", "foreignLayerUrlWhitelist"}, func(p *repositoryv1alpha1.RepositoryParameters, v []string) {
			p.DockerProxy = &repositoryv1alpha1.ContainerProxyConfig{ForeignLayerUrlWhitelist: v}
		}, observed.ForeignLayerUrlWhitelist},
		{"oci", "proxy", []string{"ociProxy", "foreignLayerUrlWhitelist"}, func(p *repositoryv1alpha1.RepositoryParameters, v []string) {
			p.OciProxy = &repositoryv1alpha1.ContainerProxyConfig{ForeignLayerUrlWhitelist: v}
		}, observed.ForeignLayerUrlWhitelist},
	}

	for _, tc := range cases {
		dispatch := getHandler(tc.format).(*dispatcher)
		build := unsetListsBuild(dispatch.types[tc.repoType])

		for _, spec := range [][]string{nil, {}, {"spec-value"}} {
			repo := &repositoryv1alpha1.Repository{}
			repo.Spec.ForProvider.Format, repo.Spec.ForProvider.Type = tc.format, tc.repoType
			tc.set(&repo.Spec.ForProvider, spec)

			current := observed
			update := unsetListsJSON(t, build(desiredRepo{repo: repo, current: &current}))
			sent, present := unsetListsPath(update, tc.path...)

			want := spec
			if spec == nil {
				want = tc.held
			}

			if !present || !slices.Equal(sent, want) {
				t.Fatalf("%s/%s %v=%v: update sent %v, want %v", tc.format, tc.repoType, tc.path, spec, sent, want)
			}

			if spec == nil {
				desired := build(desiredRepo{repo: repo})
				other := unsetListsJSON(t, desired)
				setUnsetListsPath(other, []any{"anything", "else"}, tc.path...)

				if upToDate := fieldsMatch(unsetListsJSON(t, desired), other, ""); !upToDate {
					t.Fatalf("%s/%s: unset %v is compared", tc.format, tc.repoType, tc.path)
				}
			}
		}
	}
}

// unsetListsJSON renders a request as a JSON object.
func unsetListsJSON(t *testing.T, request any) map[string]any {
	t.Helper()

	fields, err := repositoryFields(request)
	if err != nil {
		t.Fatal(err)
	}

	return fields
}

// setUnsetListsPath sets the value at the dotted path, creating objects.
func setUnsetListsPath(fields map[string]any, value any, path ...string) {
	current := fields
	for _, key := range path[:len(path)-1] {
		next, _ := current[key].(map[string]any)
		if next == nil {
			next = map[string]any{}
			current[key] = next
		}

		current = next
	}

	current[path[len(path)-1]] = value
}

// unsetListsBuild returns the build function of a typedOps value.
func unsetListsBuild(ops typeOps) func(desiredRepo) any {
	value := reflect.New(reflect.TypeOf(ops)).Elem()
	value.Set(reflect.ValueOf(ops))
	field := value.FieldByName("build")
	build := reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()

	return func(desired desiredRepo) any {
		return build.Call([]reflect.Value{reflect.ValueOf(desired)})[0].Interface()
	}
}
