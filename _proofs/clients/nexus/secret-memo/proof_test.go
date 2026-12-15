//proof:target internal/clients/nexus

package nexus

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestProofSecretMemoConsistent(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "ns"},
		Data:       map[string][]byte{"password": []byte("v1")},
	}
	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build()
	key := types.NamespacedName{Name: "creds", Namespace: "ns"}

	memo := MemoizeSecrets(kube)
	if MemoizeSecrets(memo) != memo {
		t.Fatal("M4: MemoizeSecrets wrapped a memo again")
	}

	first := &corev1.Secret{}
	if err := memo.Get(ctx, key, first); err != nil {
		t.Fatal(err)
	}

	// The Secret changes in the API server, and a caller mutates its copy.
	stored := &corev1.Secret{}
	_ = kube.Get(ctx, key, stored)
	stored.Data["password"] = []byte("v2")
	_ = kube.Update(ctx, stored)
	first.Data["password"] = []byte("mutated")

	second := &corev1.Secret{}
	if err := memo.Get(ctx, key, second); err != nil {
		t.Fatal(err)
	}

	if string(second.Data["password"]) != "v1" {
		t.Fatalf("M1/M2: second read got %q, want the first read's v1", second.Data["password"])
	}

	// A missing Secret fails, and is not cached once it exists.
	missing := types.NamespacedName{Name: "later", Namespace: "ns"}
	if err := memo.Get(ctx, missing, &corev1.Secret{}); err == nil {
		t.Fatal("M3: read of a missing Secret succeeded")
	}

	_ = kube.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "later", Namespace: "ns"}})
	if err := memo.Get(ctx, missing, &corev1.Secret{}); err != nil {
		t.Fatalf("M3: a failed read was cached: %v", err)
	}

	// Other kinds pass through.
	configMap := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "cm", Namespace: "ns"}}
	_ = kube.Create(ctx, configMap)

	if err := memo.Get(ctx, types.NamespacedName{Name: "cm", Namespace: "ns"}, &corev1.ConfigMap{}); err != nil {
		t.Fatalf("M3: ConfigMap read failed: %v", err)
	}
}
