//proof:target internal/helpers

package helpers

import (
	"reflect"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/genesary/provider-sonatype-nexus/apis"
)

func TestProofFinalizerKeepsStatus(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	checked := 0

	for gvk := range scheme.AllKnownTypes() {
		obj, err := scheme.New(gvk)
		if err != nil {
			t.Fatal(err)
		}

		managed, ok := obj.(resource.Managed)
		if !ok {
			continue
		}

		field, found := reflect.TypeOf(managed).Elem().FieldByName(statusField)
		if !found || !field.IsExported() {
			t.Fatalf("%s has no exported %s field", gvk, statusField)
		}

		managed.SetConditions(xpv2.Available())
		before := managed.DeepCopyObject()

		wiped := reflect.ValueOf(managed).Elem().FieldByName(statusField)
		wiped.Set(reflect.Zero(wiped.Type()))

		restoreStatus(managed, before)

		if managed.GetCondition(xpv2.TypeReady).Status != xpv2.Available().Status {
			t.Fatalf("%s: Ready condition not restored", gvk)
		}

		if !equality.Semantic.DeepEqual(reflect.ValueOf(managed).Elem().FieldByName(statusField).Interface(),
			reflect.ValueOf(before).Elem().FieldByName(statusField).Interface()) {
			t.Fatalf("%s: status not restored", gvk)
		}

		checked++
	}

	if checked == 0 {
		t.Fatal("no managed kinds found in the scheme")
	}

	t.Logf("checked %d managed kinds", checked)
}
