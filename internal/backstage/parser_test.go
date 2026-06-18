package backstage

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create dir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
}

func TestFindCatalogFiles(t *testing.T) {
	tmpDir := t.TempDir()

	writeFile(t, filepath.Join(tmpDir, "catalog-info.yaml"), "kind: Resource\n")
	writeFile(t, filepath.Join(tmpDir, "services", "orders", "catalog-info.yaml"), "kind: Resource\n")
	writeFile(t, filepath.Join(tmpDir, ".git", "catalog-info.yaml"), "kind: Resource\n")
	writeFile(t, filepath.Join(tmpDir, "services", "orders", "README.md"), "not yaml\n")

	files, err := FindCatalogFiles(tmpDir)
	if err != nil {
		t.Fatalf("FindCatalogFiles returned error: %v", err)
	}

	sort.Strings(files)

	want := []string{
		filepath.Join(tmpDir, "catalog-info.yaml"),
		filepath.Join(tmpDir, "services", "orders", "catalog-info.yaml"),
	}
	sort.Strings(want)

	if len(files) != len(want) {
		t.Fatalf("got %d files, want %d: got=%v want=%v", len(files), len(want), files, want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Errorf("file %d: got %s, want %s", i, files[i], want[i])
		}
	}
}
