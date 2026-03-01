package plugin

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverReadsVelocityManifest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	jarPath := filepath.Join(dir, "sample.jar")
	writeTestJar(t, jarPath, `{"id":"sample","name":"Sample","version":"1.0.0","main":"example.Main"}`)

	manifests, err := Discover(dir)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if len(manifests) != 1 {
		t.Fatalf("len(manifests) = %d; want 1", len(manifests))
	}
	if manifests[0].ID != "sample" {
		t.Fatalf("manifest ID = %q; want sample", manifests[0].ID)
	}
}

func writeTestJar(t *testing.T, path, manifestJSON string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	w, err := zw.Create(velocityManifestName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(manifestJSON)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
