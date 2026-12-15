//proof:target internal/controller/instance/blobstore

package blobstore

import (
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"sigs.k8s.io/randfill"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
)

func TestProofS3Converges(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)
	values := []*string{nil, new(""), new("a"), new("b")}

	// Ways Nexus may report a prefix: as sent, or with an empty one dropped.
	reports := []func(*string) *string{
		func(sent *string) *string { return sent },
		func(sent *string) *string {
			if sent != nil && *sent == "" {
				return nil
			}

			return sent
		},
	}

	for range 2000 {
		for _, prefix := range values {
			for _, region := range values {
				for _, report := range reports {
					cr := &instancev1alpha1.BlobStore{}
					filler.Fill(&cr.Spec.ForProvider)
					cr.Spec.ForProvider.Type, cr.Spec.ForProvider.AzureConfig = blobStoreTypeS3, nil
					cr.Spec.ForProvider.S3Config = &instancev1alpha1.S3Config{Bucket: "b", Prefix: prefix, Region: region}

					sent := generateS3BlobStore(cr)
					sent.BucketConfiguration.Bucket.Prefix = report(sent.BucketConfiguration.Bucket.Prefix)
					cr.Status.AtProvider = generateS3BlobStoreObservation(cr.Spec.ForProvider.Name, &sent)

					if !isS3BlobStoreUpToDate(cr) {
						t.Fatalf("prefix %v region %v: not up to date", s3ProofString(prefix), s3ProofString(region))
					}

					// Nexus holds another prefix or region: drift.
					for _, other := range []string{"", "c"} {
						drifted := sent
						drifted.BucketConfiguration.Bucket = v395.S3BlobStoreApiBucket{Name: "b", Prefix: new(other), Region: sent.BucketConfiguration.Bucket.Region}
						cr.Status.AtProvider = generateS3BlobStoreObservation(cr.Spec.ForProvider.Name, &drifted)

						if want := prefix == nil || *prefix == other; isS3BlobStoreUpToDate(cr) != want {
							t.Fatalf("prefix %v, Nexus holds %q: up to date = %t", s3ProofString(prefix), other, !want)
						}

						drifted.BucketConfiguration.Bucket = v395.S3BlobStoreApiBucket{Name: "b", Prefix: sent.BucketConfiguration.Bucket.Prefix, Region: other}
						cr.Status.AtProvider = generateS3BlobStoreObservation(cr.Spec.ForProvider.Name, &drifted)

						if want := region == nil || *region == other; isS3BlobStoreUpToDate(cr) != want {
							t.Fatalf("region %v, Nexus holds %q: up to date = %t", s3ProofString(region), other, !want)
						}
					}
				}
			}
		}
	}
}

func s3ProofString(value *string) string {
	if value == nil {
		return "<unset>"
	}

	return `"` + *value + `"`
}
