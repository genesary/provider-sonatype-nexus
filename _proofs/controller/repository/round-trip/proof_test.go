//proof:target internal/controller/content/repository

package repository

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unsafe"

	"sigs.k8s.io/randfill"

	repositoryv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/content/v1alpha1"
)

// roundTripField returns the unexported field name of the typedOps value ops,
// as a callable value.
func roundTripField(ops any, name string) reflect.Value {
	value := reflect.New(reflect.TypeOf(ops)).Elem()
	value.Set(reflect.ValueOf(ops))
	field := value.FieldByName(name)

	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
}

// roundTripMissing matches the error of a generated model missing a
// required property.
var roundTripMissing = regexp.MustCompile(`no value given for required property (\w+)`)

// roundTripEcho returns the repository Nexus reports after storing the
// request encoded: the request itself, decorated with the format, type and
// URL Nexus adds, and with the zero value of every other property the
// response type requires but the request leaves out, standing for the
// server defaults. None of those is in the request, so none is compared.
func roundTripEcho(t *testing.T, encoded []byte, respType reflect.Type, format, repoType string) any {
	t.Helper()

	fields := map[string]any{}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}

	fields["format"] = format
	fields["type"] = repoType
	fields["url"] = "http://nexus.example/repository/x"

	for range 10 {
		decorated, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}

		echoed := reflect.New(respType).Interface()

		err = json.Unmarshal(decorated, echoed)
		if err == nil {
			return echoed
		}

		missing := roundTripMissing.FindStringSubmatch(err.Error())
		if missing == nil {
			t.Fatalf("%s/%s: the response type cannot hold the request: %v", format, repoType, err)
		}

		fields[missing[1]] = roundTripZero(t, respType, missing[1])
	}

	t.Fatalf("%s/%s: too many missing properties", format, repoType)

	return nil
}

// roundTripZero returns the JSON zero value of the property of structType
// whose JSON name is property.
func roundTripZero(t *testing.T, structType reflect.Type, property string) any {
	t.Helper()

	for i := range structType.NumField() {
		field := structType.Field(i)
		if strings.Split(field.Tag.Get("json"), ",")[0] != property {
			continue
		}

		fieldType := field.Type
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}

		encoded, err := json.Marshal(reflect.New(fieldType).Interface())
		if err != nil {
			t.Fatal(err)
		}

		var zero any
		_ = json.Unmarshal(encoded, &zero)

		return zero
	}

	t.Fatalf("%s has no property %s", structType, property)

	return nil
}

func TestProofRepositoryRoundTrip(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3).MaxDepth(6)
	checked := 0

	for _, format := range supportedFormats() {
		dispatch, ok := getHandler(format).(*dispatcher)
		if !ok {
			t.Fatalf("%s: handler is not a dispatcher", format)
		}

		for repoType, ops := range dispatch.types {
			build := roundTripField(ops, "build")
			get := roundTripField(ops, "get")
			respType := get.Type().Out(0).Elem()

			for range 300 {
				repo := &repositoryv1alpha1.Repository{}
				filler.Fill(&repo.Spec.ForProvider)
				repo.Spec.ForProvider.Format = format
				repo.Spec.ForProvider.Type = repoType

				desired := desiredRepo{repo: repo}
				request := build.Call([]reflect.Value{reflect.ValueOf(desired)})[0].Interface()

				encoded, err := json.Marshal(request)
				if err != nil {
					t.Fatalf("%s/%s: %v", format, repoType, err)
				}

				echoed := roundTripEcho(t, encoded, respType, format, repoType)

				upToDate, _, err := isUpToDate(request, echoed)
				if err != nil || !upToDate {
					reencoded, _ := json.Marshal(echoed)
					t.Fatalf("%s/%s: the echoed repository is not up to date\nsent:   %s\nechoed: %s", format, repoType, encoded, reencoded)
				}

				checked++
			}
		}
	}

	t.Logf("checked %d random repositories", checked)
}
