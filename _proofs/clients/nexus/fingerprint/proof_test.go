//proof:target internal/clients/nexus

package nexus

import (
	"context"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestProofFingerprintTracksInputs(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)

	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "ns", UID: "uid-a"}, Data: map[string][]byte{"k": []byte("1"), "j": []byte("1")}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "b", Namespace: "ns", UID: "uid-b"}, Data: map[string][]byte{"k": []byte("1")}},
	).Build()

	sel := func(name, key string) *xpv2.LocalSecretKeySelector {
		return &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: name}, Key: key}
	}

	fp := func(spec any, selectors ...*xpv2.LocalSecretKeySelector) string {
		got, err := CredentialsFingerprint(ctx, kube, "ns", spec, selectors...)
		if err != nil {
			t.Fatal(err)
		}

		return got
	}

	if fp(nil) != "" || fp(nil, nil, nil) != "" {
		t.Fatal("F1: no inputs gave a non-empty fingerprint")
	}

	base := fp(map[string]string{"user": "x"}, sel("a", "k"), nil)
	if base == "" || base != fp(map[string]string{"user": "x"}, sel("a", "k"), nil) {
		t.Fatal("F1/F2: fingerprint empty or not deterministic")
	}

	variants := map[string]string{
		"spec":       fp(map[string]string{"user": "y"}, sel("a", "k"), nil),
		"no spec":    fp(nil, sel("a", "k"), nil),
		"key":        fp(map[string]string{"user": "x"}, sel("a", "j"), nil),
		"secret":     fp(map[string]string{"user": "x"}, sel("b", "k"), nil),
		"position":   fp(map[string]string{"user": "x"}, nil, sel("a", "k")),
		"arity":      fp(map[string]string{"user": "x"}, sel("a", "k")),
		"nil spec 2": fp(nil, sel("a", "k")),
	}

	stored := &corev1.Secret{}
	_ = kube.Get(ctx, types.NamespacedName{Name: "a", Namespace: "ns"}, stored)
	stored.Data["k"] = []byte("2")
	_ = kube.Update(ctx, stored)
	variants["content"] = fp(map[string]string{"user": "x"}, sel("a", "k"), nil)

	seen := map[string]string{base: "base"}
	for name, got := range variants {
		if other, dup := seen[got]; dup {
			t.Errorf("F3: %q and %q have the same fingerprint", name, other)
		}

		seen[got] = name
	}
}
