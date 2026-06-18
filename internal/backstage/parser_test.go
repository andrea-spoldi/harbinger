package backstage

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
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

func TestDecodeManifests(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: orders-service
spec:
  type: service
  owner: team-payments
---
apiVersion: backstage.io/v1alpha1
kind: Resource
metadata:
  name: orders-queue
  annotations:
    harbinger.io/module: company/sqs-queue
spec:
  type: sqs-queue
  owner: team-payments
`)

	docs, err := decodeManifests(data)
	if err != nil {
		t.Fatalf("decodeManifests returned error: %v", err)
	}

	if len(docs) != 2 {
		t.Fatalf("got %d documents, want 2", len(docs))
	}
	if docs[0].Kind != "Component" || docs[0].Metadata.Name != "orders-service" {
		t.Errorf("doc 0: got kind=%s name=%s, want kind=Component name=orders-service", docs[0].Kind, docs[0].Metadata.Name)
	}
	if docs[1].Kind != "Resource" || docs[1].Metadata.Name != "orders-queue" {
		t.Errorf("doc 1: got kind=%s name=%s, want kind=Resource name=orders-queue", docs[1].Kind, docs[1].Metadata.Name)
	}
	if docs[1].Metadata.Annotations["harbinger.io/module"] != "company/sqs-queue" {
		t.Errorf("doc 1: got module annotation %q, want company/sqs-queue", docs[1].Metadata.Annotations["harbinger.io/module"])
	}
}

func TestBuildComponent_HappyPath(t *testing.T) {
	doc := BackstageManifest{
		APIVersion: "backstage.io/v1alpha1",
		Kind:       "Resource",
		Metadata: Metadata{
			Name: "orders-table",
			Annotations: map[string]string{
				"harbinger.io/provider": "terraform",
				"harbinger.io/module":   "company/dynamodb-table",
				"harbinger.io/profile":  "small",
			},
		},
		Spec: Spec{
			Type:  "dynamodb-table",
			Owner: "team-payments",
		},
	}

	component, moduleConfig, err := buildComponent(doc, "catalog-info.yaml")
	if err != nil {
		t.Fatalf("buildComponent returned error: %v", err)
	}

	if component.Type != "backstage.orders-table" {
		t.Errorf("got Type %q, want backstage.orders-table", component.Type)
	}
	if component.Name != "orders-table" {
		t.Errorf("got Name %q, want orders-table", component.Name)
	}
	if component.Parameters["profile"] != "small" {
		t.Errorf("got Parameters[profile] %v, want small", component.Parameters["profile"])
	}
	if component.Parameters["owner"] != "team-payments" {
		t.Errorf("got Parameters[owner] %v, want team-payments", component.Parameters["owner"])
	}
	if _, hasProvider := component.Parameters["provider"]; hasProvider {
		t.Errorf("Parameters should not contain a provider key, got %v", component.Parameters)
	}
	if _, hasModule := component.Parameters["module"]; hasModule {
		t.Errorf("Parameters should not contain a module key, got %v", component.Parameters)
	}

	if moduleConfig.Source != "company/dynamodb-table" {
		t.Errorf("got ModuleConfig.Source %q, want company/dynamodb-table", moduleConfig.Source)
	}
}

func TestBuildComponent_Errors(t *testing.T) {
	tests := []struct {
		name    string
		doc     BackstageManifest
		wantErr string
	}{
		{
			name: "missing metadata.name",
			doc: BackstageManifest{
				Kind: "Resource",
				Metadata: Metadata{
					Annotations: map[string]string{"harbinger.io/module": "company/dynamodb-table"},
				},
			},
			wantErr: "metadata.name is required",
		},
		{
			name: "missing harbinger.io/module",
			doc: BackstageManifest{
				Kind:     "Resource",
				Metadata: Metadata{Name: "broken-resource", Annotations: map[string]string{"harbinger.io/provider": "terraform"}},
			},
			wantErr: "missing the required harbinger.io/module annotation",
		},
		{
			name: "unsupported provider",
			doc: BackstageManifest{
				Kind: "Resource",
				Metadata: Metadata{
					Name: "cdktf-resource",
					Annotations: map[string]string{
						"harbinger.io/provider": "cdktf",
						"harbinger.io/module":   "company/dynamodb-table",
					},
				},
			},
			wantErr: "unsupported harbinger.io/provider",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := buildComponent(tc.doc, "catalog-info.yaml")
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("got error %q, want it to contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestParseProject_HappyPath(t *testing.T) {
	tmpDir := t.TempDir()

	fixture, err := os.ReadFile("testdata/valid-resource.yaml")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	writeFile(t, filepath.Join(tmpDir, "catalog-info.yaml"), string(fixture))

	result, err := ParseProject(tmpDir, false)
	if err != nil {
		t.Fatalf("ParseProject returned error: %v", err)
	}

	if len(result.Components) != 1 {
		t.Fatalf("got %d components, want 1", len(result.Components))
	}

	component := result.Components[0]
	if component.Name != "orders-table" || component.Type != "backstage.orders-table" {
		t.Errorf("got component Name=%s Type=%s, want Name=orders-table Type=backstage.orders-table", component.Name, component.Type)
	}

	moduleConfig, ok := result.ModuleConfigs[component.Type]
	if !ok {
		t.Fatalf("no ModuleConfig found for type %s", component.Type)
	}
	if moduleConfig.Source != "company/dynamodb-table" {
		t.Errorf("got ModuleConfig.Source %q, want company/dynamodb-table", moduleConfig.Source)
	}
}

func TestParseProject_SkipsNonResourceKinds(t *testing.T) {
	tmpDir := t.TempDir()

	fixture, err := os.ReadFile("testdata/multi-doc.yaml")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	writeFile(t, filepath.Join(tmpDir, "catalog-info.yaml"), string(fixture))

	result, err := ParseProject(tmpDir, false)
	if err != nil {
		t.Fatalf("ParseProject returned error: %v", err)
	}

	if len(result.Components) != 1 {
		t.Fatalf("got %d components, want 1 (the Component doc should be skipped)", len(result.Components))
	}
	if result.Components[0].Name != "orders-queue" {
		t.Errorf("got component %s, want orders-queue", result.Components[0].Name)
	}
}

func TestParseProject_DuplicateNameAcrossFiles(t *testing.T) {
	tmpDir := t.TempDir()

	fixtureA, err := os.ReadFile("testdata/duplicate-a.yaml")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	fixtureB, err := os.ReadFile("testdata/duplicate-b.yaml")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	writeFile(t, filepath.Join(tmpDir, "service-a", "catalog-info.yaml"), string(fixtureA))
	writeFile(t, filepath.Join(tmpDir, "service-b", "catalog-info.yaml"), string(fixtureB))

	_, err = ParseProject(tmpDir, false)
	if err == nil {
		t.Fatal("expected an error for duplicate resource names, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate Backstage resource name") {
		t.Errorf("got error %q, want it to mention duplicate Backstage resource name", err.Error())
	}
	if !strings.Contains(err.Error(), "shared-name") {
		t.Errorf("got error %q, want it to mention the duplicated name shared-name", err.Error())
	}
}
