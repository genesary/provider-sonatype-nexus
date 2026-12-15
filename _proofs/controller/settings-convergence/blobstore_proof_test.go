//proof:target internal/controller/instance/blobstore

package blobstore

import (
	"bytes"
	"encoding/json"
	"testing"

	v395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	"sigs.k8s.io/randfill"

	instancev1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/instance/v1alpha1"
)

func TestProofFileAndAzureBlobStoresConverge(t *testing.T) {
	filler := randfill.New().NilChance(0.3).NumElements(0, 3)

	for range 5000 {
		file := &instancev1alpha1.BlobStore{}
		filler.Fill(&file.Spec.ForProvider)
		file.Spec.ForProvider.Type, file.Spec.ForProvider.S3Config, file.Spec.ForProvider.AzureConfig = "File", nil, nil

		if path := file.Spec.ForProvider.Path; path != nil && *path == "" {
			*path = "x" // Nexus rejects an empty path with 400.
		}

		// The File endpoint reports the blob store without its name.
		fields := map[string]any{}
		encoded, _ := json.Marshal(generateFileBlobStore(file))
		decoder := json.NewDecoder(bytes.NewReader(encoded))
		decoder.UseNumber()
		_ = decoder.Decode(&fields)
		delete(fields, "name")
		encoded, _ = json.Marshal(fields)

		var echoedFile v395.FileBlobStoreApiModel
		if err := json.Unmarshal(encoded, &echoedFile); err != nil {
			t.Fatal(err)
		}

		file.Status.AtProvider = generateFileBlobStoreObservation(file.Spec.ForProvider.Name, &echoedFile)
		if !isFileBlobStoreUpToDate(file) {
			t.Fatalf("File blob store %+v does not converge", file.Spec.ForProvider)
		}

		azure := &instancev1alpha1.BlobStore{}
		filler.Fill(&azure.Spec.ForProvider)
		azure.Spec.ForProvider.Type, azure.Spec.ForProvider.S3Config = "Azure", nil

		echoedAzure := generateAzureBlobStore(azure, "key")
		azure.Status.AtProvider = generateAzureBlobStoreObservation(azure.Spec.ForProvider.Name, &echoedAzure)

		if !isAzureBlobStoreUpToDate(azure) {
			t.Fatalf("Azure blob store %+v does not converge", azure.Spec.ForProvider)
		}
	}
}
