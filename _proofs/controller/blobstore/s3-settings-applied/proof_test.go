//proof:target internal/controller/instance/blobstore

package blobstore

import (
	"context"
	"reflect"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
)

// s3SettingsDeprecated are the S3Config fields documented as ignored.
var s3SettingsDeprecated = map[string]bool{"ExpirationDays": true}

// s3SettingsSent maps each S3Config field to what the request carries for it.
var s3SettingsSent = map[string]func(v395.S3BlobStoreApiBucketConfiguration) any{
	"Bucket":                   func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.Bucket.Name },
	"Prefix":                   func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.Bucket.GetPrefix() },
	"Region":                   func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.Bucket.Region },
	"Endpoint":                 func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.AdvancedBucketConnection.GetEndpoint() },
	"ForcePathStyle":           func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.AdvancedBucketConnection.GetForcePathStyle() },
	"AssumeRole":               func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.BucketSecurity.GetRole() },
	"AccessKeyIDSecretRef":     func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.BucketSecurity.GetAccessKeyId() },
	"SecretAccessKeySecretRef": func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.BucketSecurity.GetSecretAccessKey() },
	"SessionTokenSecretRef":    func(b v395.S3BlobStoreApiBucketConfiguration) any { return b.BucketSecurity.GetSessionToken() },
}

func s3SettingsExternal(t *testing.T, objs ...client.Object) (*external, client.Client) {
	t.Helper()

	scheme := runtime.NewScheme()
	_ = instancev1alpha1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()

	return &external{kube: kube}, kube
}

func TestProofS3SettingsApplied(t *testing.T) {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: "ns"}, Data: map[string][]byte{}}

	// Set every field of S3Config to a value of its own, and the value each
	// must reach the request with.
	config := instancev1alpha1.S3Config{}
	want := map[string]any{}
	configValue := reflect.ValueOf(&config).Elem()

	for i := range configValue.NumField() {
		field := configValue.Type().Field(i)
		if s3SettingsDeprecated[field.Name] {
			continue
		}

		if s3SettingsSent[field.Name] == nil {
			t.Fatalf("S3Config.%s has no counterpart in the request", field.Name)
		}

		value := "value-of-" + field.Name

		switch target := configValue.Field(i).Addr().Interface().(type) {
		case *string:
			*target = value
		case **string:
			*target = &value
		case **bool:
			*target, want[field.Name] = new(true), true

			continue
		case **xpv2.LocalSecretKeySelector:
			*target = &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "s"}, Key: field.Name}
			secret.Data[field.Name] = []byte(value)
		default:
			t.Fatalf("S3Config.%s has an unhandled type %s", field.Name, field.Type)
		}

		want[field.Name] = value
	}

	cr := &instancev1alpha1.BlobStore{ObjectMeta: metav1.ObjectMeta{Name: "s3", Namespace: "ns"}}
	cr.Spec.ForProvider = instancev1alpha1.BlobStoreParameters{Name: "s3", Type: blobStoreTypeS3, S3Config: &config}

	e, kube := s3SettingsExternal(t, secret)

	model, fingerprint, err := e.resolveS3BlobStore(context.Background(), cr)
	if err != nil {
		t.Fatal(err)
	}

	for name, value := range want {
		if got := s3SettingsSent[name](model.BucketConfiguration); got != value {
			t.Errorf("S3Config.%s = %v is sent as %v", name, value, got)
		}
	}

	// Changing any referenced Secret changes the fingerprint.
	for name := range secret.Data {
		secret.Data[name] = []byte("rotated")

		if err := kube.Update(context.Background(), secret); err != nil {
			t.Fatal(err)
		}

		next, err := credentialsFingerprint(context.Background(), kube, cr)
		if err != nil || next == fingerprint {
			t.Fatalf("rotating %s: fingerprint %q → %q, %v", name, fingerprint, next, err)
		}

		fingerprint = next
	}

	// Nexus reports what it was sent, the secrets aside: up to date. Any
	// other endpoint, path style or role is drift.
	cr.Status.AtProvider = generateS3BlobStoreObservation("s3", &model)
	if !isS3BlobStoreUpToDate(cr) {
		t.Fatalf("the echoed request is not up to date: %+v", cr.Status.AtProvider)
	}

	for name, perturb := range map[string]func(*instancev1alpha1.BlobStoreObservation){
		"Endpoint":       func(o *instancev1alpha1.BlobStoreObservation) { o.Endpoint = new("other") },
		"ForcePathStyle": func(o *instancev1alpha1.BlobStoreObservation) { o.ForcePathStyle = new(false) },
		"AssumeRole":     func(o *instancev1alpha1.BlobStoreObservation) { o.AssumeRole = nil },
	} {
		observed := cr.Status.AtProvider
		perturb(&cr.Status.AtProvider)

		if isS3BlobStoreUpToDate(cr) {
			t.Errorf("%s changed in Nexus is not drift", name)
		}

		cr.Status.AtProvider = observed
	}

	// A Secret that cannot be read fails before any request.
	e, _ = s3SettingsExternal(t)
	if _, _, err := e.resolveS3BlobStore(context.Background(), cr); err == nil {
		t.Fatal("a missing Secret did not fail")
	}
}
