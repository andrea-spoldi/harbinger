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
