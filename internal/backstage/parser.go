package backstage

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"harbinger/internal/config"
	"harbinger/internal/models"
)

// FindCatalogFiles recursively finds all files named catalog-info.yaml under
// rootDir, skipping hidden directories (like .git).
func FindCatalogFiles(rootDir string) ([]string, error) {
	var files []string

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
			return filepath.SkipDir
		}

		if !info.IsDir() && info.Name() == "catalog-info.yaml" {
			files = append(files, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking directory %s: %w", rootDir, err)
	}

	return files, nil
}

// decodeManifests decodes one or more YAML documents from data into
// BackstageManifest values. Backstage catalog files may contain multiple
// ----separated documents.
func decodeManifests(data []byte) ([]BackstageManifest, error) {
	var docs []BackstageManifest

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc BackstageManifest
		if err := decoder.Decode(&doc); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		docs = append(docs, doc)
	}

	return docs, nil
}

const (
	annotationProvider = "harbinger.io/provider"
	annotationModule   = "harbinger.io/module"
	annotationVersion  = "harbinger.io/version"
	annotationPrefix   = "harbinger.io/"
	supportedProvider  = "terraform"
)

// buildComponent maps a single kind: Resource Backstage manifest document
// into a ResourceComponent and the ModuleConfig describing its literal
// Terraform module source. sourceFile is used only for error messages.
func buildComponent(doc BackstageManifest, sourceFile string) (models.ResourceComponent, config.ModuleConfig, error) {
	name := strings.TrimSpace(doc.Metadata.Name)
	if name == "" {
		return models.ResourceComponent{}, config.ModuleConfig{}, fmt.Errorf("%s: metadata.name is required for a Resource manifest", sourceFile)
	}

	annotations := doc.Metadata.Annotations

	if provider, ok := annotations[annotationProvider]; ok && provider != supportedProvider {
		return models.ResourceComponent{}, config.ModuleConfig{}, fmt.Errorf(
			"%s: resource %q has unsupported %s %q (only %q is supported)",
			sourceFile, name, annotationProvider, provider, supportedProvider)
	}

	module := strings.TrimSpace(annotations[annotationModule])
	if module == "" {
		return models.ResourceComponent{}, config.ModuleConfig{}, fmt.Errorf(
			"%s: resource %q is missing the required %s annotation", sourceFile, name, annotationModule)
	}

	moduleConfig := config.ModuleConfig{Source: module}
	if version, ok := annotations[annotationVersion]; ok {
		moduleConfig.Version = version
	}

	params := make(map[string]interface{})
	for key, value := range annotations {
		if key == annotationProvider || key == annotationModule || key == annotationVersion {
			continue
		}
		if !strings.HasPrefix(key, annotationPrefix) {
			continue
		}
		params[strings.TrimPrefix(key, annotationPrefix)] = value
	}

	if doc.Spec.Owner != "" {
		params["owner"] = doc.Spec.Owner
	}

	component := models.ResourceComponent{
		Type:       "backstage." + name,
		Name:       name,
		Parameters: params,
		SourceFile: sourceFile,
	}

	return component, moduleConfig, nil
}

// ParseResult holds everything ParseProject extracted from a project's
// Backstage catalog-info.yaml files.
type ParseResult struct {
	Components    []models.ResourceComponent
	ModuleConfigs map[string]config.ModuleConfig
}

// ParseProject finds and parses every catalog-info.yaml file under
// projectDir, returning a ResourceComponent and a ModuleConfig (keyed by
// Component.Type) for every kind: Resource document found.
func ParseProject(projectDir string, verbose bool) (*ParseResult, error) {
	files, err := FindCatalogFiles(projectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to find Backstage catalog files: %w", err)
	}

	if verbose {
		fmt.Printf("Debug: Found %d catalog-info.yaml files\n", len(files))
	}

	result := &ParseResult{ModuleConfigs: make(map[string]config.ModuleConfig)}
	seenNames := make(map[string]string)

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", file, err)
		}

		docs, err := decodeManifests(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse YAML in %s: %w", file, err)
		}

		for _, doc := range docs {
			if doc.Kind != "Resource" {
				continue
			}

			component, moduleConfig, err := buildComponent(doc, file)
			if err != nil {
				return nil, err
			}

			if existingFile, ok := seenNames[component.Name]; ok {
				return nil, fmt.Errorf(
					"duplicate Backstage resource name %q found in both %s and %s",
					component.Name, existingFile, file)
			}
			seenNames[component.Name] = file

			result.Components = append(result.Components, component)
			result.ModuleConfigs[component.Type] = moduleConfig

			if verbose {
				fmt.Printf("Debug: Parsed Backstage resource %s from %s (module=%s)\n", component.Name, file, moduleConfig.Source)
			}
		}
	}

	return result, nil
}
