package main

import (
	"os"
	"path/filepath"
	"testing"

	"harbinger/internal/config"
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

func TestLoadComponents_BackstageSource(t *testing.T) {
	tmpDir := t.TempDir()

	fixture, err := os.ReadFile("../../internal/backstage/testdata/valid-resource.yaml")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	writeFile(t, filepath.Join(tmpDir, "catalog-info.yaml"), string(fixture))

	moduleManifest := &config.ModuleManifest{Modules: make(map[string]config.ModuleConfig)}

	components, err := loadComponents("backstage", tmpDir, nil, nil, false, moduleManifest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(components))
	}

	if components[0].Type != "backstage.orders-table" {
		t.Errorf("expected type %q, got %q", "backstage.orders-table", components[0].Type)
	}

	moduleConfig, ok := moduleManifest.Modules["backstage.orders-table"]
	if !ok {
		t.Fatalf("expected moduleManifest.Modules to contain %q", "backstage.orders-table")
	}
	if moduleConfig.Source != "company/dynamodb-table" {
		t.Errorf("expected module source %q, got %q", "company/dynamodb-table", moduleConfig.Source)
	}
}

func TestLoadComponents_UnsupportedSource(t *testing.T) {
	_, err := loadComponents("bogus", ".", nil, nil, false, &config.ModuleManifest{})
	if err == nil {
		t.Fatal("expected an error for an unsupported source, got nil")
	}
}

func TestLoadComponents_AnnotationsSource(t *testing.T) {
	tmpDir := t.TempDir()

	components, err := loadComponents("annotations", tmpDir, []string{"go"}, nil, false, &config.ModuleManifest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(components) != 0 {
		t.Fatalf("expected 0 components from an empty project, got %d", len(components))
	}
}
