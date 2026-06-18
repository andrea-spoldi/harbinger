package backstage

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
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
