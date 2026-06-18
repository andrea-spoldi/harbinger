package backstage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
