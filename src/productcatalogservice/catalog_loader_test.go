
package main

import (
	"os"
	"path/filepath"
	"testing"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/productcatalogservice/genproto"
)

func TestLoadCatalogFromLocalFileSuccess(t *testing.T) {
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	content := `{
		"products": [
			{
				"id": "test001",
				"name": "Test Product",
				"description": "Product description",
				"categories": ["test"]
			}
		]
	}`

	if err := os.WriteFile(filepath.Join(tempDir, "products.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	catalog := &pb.ListProductsResponse{}

	if err := loadCatalogFromLocalFile(catalog); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got, want := len(catalog.Products), 1; got != want {
		t.Fatalf("got %d products, want %d", got, want)
	}

	if got, want := catalog.Products[0].Name, "Test Product"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLoadCatalogFromLocalFileNotFound(t *testing.T) {
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	catalog := &pb.ListProductsResponse{}

	err = loadCatalogFromLocalFile(catalog)
	if err == nil {
		t.Fatal("expected an error when products.json is missing")
	}
}

func TestLoadCatalogFromLocalFileInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	invalidJSON := `{"products": [invalid JSON]}`

	if err := os.WriteFile(filepath.Join(tempDir, "products.json"), []byte(invalidJSON), 0644); err != nil {
		t.Fatal(err)
	}

	catalog := &pb.ListProductsResponse{}

	err = loadCatalogFromLocalFile(catalog)
	if err == nil {
		t.Fatal("expected an error when products.json contains invalid JSON")
	}
}

func TestLoadCatalogUsesLocalFile(t *testing.T) {
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalDir)

	t.Setenv("ALLOYDB_CLUSTER_NAME", "")

	content := `{
		"products": [
			{
				"id": "test002",
				"name": "Local Catalog Product",
				"description": "Loaded from local file",
				"categories": ["test"]
			}
		]
	}`

	if err := os.WriteFile(filepath.Join(tempDir, "products.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	catalog := &pb.ListProductsResponse{}

	if err := loadCatalog(catalog); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got, want := len(catalog.Products), 1; got != want {
		t.Fatalf("got %d products, want %d", got, want)
	}

	if got, want := catalog.Products[0].Name, "Local Catalog Product"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
