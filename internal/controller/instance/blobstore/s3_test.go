package blobstore

import (
	"context"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/internal/clients/nexus"
)

// Fixtures of the S3 blob store tests.
const (
	// testS3Name is the name of the S3 blob store.
	testS3Name = "test-s3-blobstore"
	// testS3SecretName is the name of the S3 credentials Secret.
	testS3SecretName = "minio"
	// testS3Endpoint is the custom endpoint of the S3 blob store.
	testS3Endpoint = "https://minio.example"
	// testS3Role is the IAM role the S3 blob store assumes.
	testS3Role = "arn:aws:iam::1:role/nexus"
)

// newS3CredentialsSecret returns the Secret holding the S3 credentials.
func newS3CredentialsSecret() *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testS3SecretName, Namespace: testNamespace},
		Data: map[string][]byte{
			"user":     []byte("access-key-id"),
			"password": []byte("secret-access-key"),
			"token":    []byte("session-token"),
		},
	}
}

// newS3BlobStoreCR returns an S3 BlobStore that sets every S3 setting.
func newS3BlobStoreCR() *instancev1alpha1.BlobStore {
	secret := func(key string) *xpv2.LocalSecretKeySelector {
		return &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: testS3SecretName}, Key: key}
	}

	cr := newBlobStoreCR(testS3Name, blobStoreTypeS3)
	cr.Namespace = testNamespace
	cr.Spec.ForProvider.S3Config = &instancev1alpha1.S3Config{
		Bucket:                   "artifacts",
		Endpoint:                 new(testS3Endpoint),
		ForcePathStyle:           new(true),
		AssumeRole:               new(testS3Role),
		AccessKeyIDSecretRef:     secret("user"),
		SecretAccessKeySecretRef: secret("password"),
		SessionTokenSecretRef:    secret("token"),
	}

	return cr
}

// newObservedS3BlobStore returns the S3 blob store Nexus reports for
// newS3BlobStoreCR. Nexus reports a placeholder for the secret access key
// and the session token.
func newObservedS3BlobStore() *v395.S3BlobStoreApiModel {
	const placeholder = "#~NXRM~PLACEHOLDER~PASSWORD~#"

	return &v395.S3BlobStoreApiModel{
		Name: testS3Name,
		BucketConfiguration: v395.S3BlobStoreApiBucketConfiguration{
			Bucket: v395.S3BlobStoreApiBucket{Name: "artifacts", Region: defaultS3Region},
			BucketSecurity: &v395.S3BlobStoreApiBucketSecurity{
				AccessKeyId:     new("access-key-id"),
				SecretAccessKey: new(placeholder),
				Role:            new(testS3Role),
				SessionToken:    new(placeholder),
			},
			AdvancedBucketConnection: &v395.S3BlobStoreApiAdvancedBucketConnection{
				Endpoint:       new(testS3Endpoint),
				ForcePathStyle: new(true),
			},
		},
	}
}

// newS3TestExternal returns an *external for S3 blob stores, reading Secrets
// from objs.
func newS3TestExternal(t *testing.T, s3 *mockS3Client, objs ...client.Object) (*external, client.Client) {
	t.Helper()

	builder := fake.NewClientBuilder().WithScheme(newTestScheme(t)).WithObjects(objs...)
	for _, obj := range objs {
		if bs, ok := obj.(*instancev1alpha1.BlobStore); ok {
			builder = builder.WithStatusSubresource(bs)
		}
	}

	kube := builder.Build()

	e := newTestExternal(nil, s3, nil)
	e.kube = kube

	return e, kube
}

// TestS3SettingsApplied verifies that every S3 setting of the spec reaches
// Nexus, that rotating a credentials Secret is reported as drift and
// re-applied, and that connection settings changed in Nexus are drift.
func TestS3SettingsApplied(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cr := newS3BlobStoreCR()
	secret := newS3CredentialsSecret()
	observed := newObservedS3BlobStore()

	var created bool

	s3 := &mockS3Client{
		GetFn: func(_ string) (*v395.S3BlobStoreApiModel, error) {
			if !created {
				return nil, nexus.ErrNotFound
			}

			return observed, nil
		},
		CreateFn: func(_ v395.S3BlobStoreApiModel) error {
			created = true

			return nil
		},
	}

	e, kube := newS3TestExternal(t, s3, cr, secret)

	observe := func(step string, wantUpToDate bool) {
		t.Helper()

		obs, err := e.Observe(ctx, cr)
		if err != nil {
			t.Fatalf("%s: Observe() unexpected error: %v", step, err)
		}

		if obs.ResourceUpToDate != wantUpToDate {
			t.Fatalf("%s: Observe() up to date = %v, want %v", step, obs.ResourceUpToDate, wantUpToDate)
		}
	}

	_, err := e.Create(ctx, cr)
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	sent := s3.CreateCalls[0].BS.BucketConfiguration
	if got := sent.AdvancedBucketConnection; got == nil || got.GetEndpoint() != testS3Endpoint || !got.GetForcePathStyle() {
		t.Errorf("Create() advancedBucketConnection = %+v, want the endpoint and path-style access", got)
	}

	if got := sent.BucketSecurity; got == nil || got.GetAccessKeyId() != "access-key-id" || got.GetSecretAccessKey() != "secret-access-key" ||
		got.GetSessionToken() != "session-token" || got.GetRole() != testS3Role {
		t.Errorf("Create() bucketSecurity = %+v, want the Secret values and the role", got)
	}

	if cr.Status.AtProvider.CredentialsFingerprint == "" {
		t.Fatal("Create() recorded no credentials fingerprint")
	}

	observe("after create", true)

	secret.Data["password"] = []byte("rotated-secret-access-key")

	err = kube.Update(ctx, secret)
	if err != nil {
		t.Fatalf("rotating secret: %v", err)
	}

	observe("after rotation", false)

	_, err = e.Update(ctx, cr)
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}

	if got := s3.UpdateCalls[0].BS.BucketConfiguration.BucketSecurity.GetSecretAccessKey(); got != "rotated-secret-access-key" {
		t.Errorf("Update() secretAccessKey = %q, want the rotated one", got)
	}

	observe("after update", true)

	observed.BucketConfiguration.AdvancedBucketConnection.ForcePathStyle = new(false)
	observe("after path style changed in Nexus", false)

	observed.BucketConfiguration.AdvancedBucketConnection = &v395.S3BlobStoreApiAdvancedBucketConnection{Endpoint: new("https://s3.example"), ForcePathStyle: new(true)}
	observe("after endpoint changed in Nexus", false)
}

// TestS3MissingCredentialsSecret verifies that an S3 blob store whose
// credentials Secret is missing or holds an empty value is not sent to Nexus.
func TestS3MissingCredentialsSecret(t *testing.T) {
	t.Parallel()

	empty := newS3CredentialsSecret()
	empty.Data["token"] = nil

	tests := map[string]struct {
		objs    []client.Object
		wantErr string
	}{
		"MissingSecret": {wantErr: errFingerprint},
		"EmptyValue":    {objs: []client.Object{empty}, wantErr: errGetS3Credentials},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s3 := &mockS3Client{}
			e, _ := newS3TestExternal(t, s3, tc.objs...)

			_, err := e.Create(context.Background(), newS3BlobStoreCR())
			expectError(t, "Create", err, tc.wantErr, nil)

			if len(s3.CreateCalls) != 0 {
				t.Errorf("Create() sent %d requests, want none", len(s3.CreateCalls))
			}
		})
	}
}

// TestS3WithoutCredentialsReadsNoSecret verifies that an S3 blob store that
// references no Secret is created without bucket security and reads nothing.
func TestS3WithoutCredentialsReadsNoSecret(t *testing.T) {
	t.Parallel()

	cr := newBlobStoreCR(testS3Name, blobStoreTypeS3)
	cr.Spec.ForProvider.S3Config = &instancev1alpha1.S3Config{Bucket: "artifacts", Endpoint: new(testS3Endpoint)}

	s3 := &mockS3Client{}
	e := newTestExternal(nil, s3, nil)

	_, err := e.Create(context.Background(), cr)
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	if security := s3.CreateCalls[0].BS.BucketConfiguration.BucketSecurity; security != nil {
		t.Errorf("Create() bucketSecurity = %+v, want none", security)
	}
}
