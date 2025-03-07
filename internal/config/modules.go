package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ModuleManifest represents the full module configuration
type ModuleManifest struct {
	Version     string                  `yaml:"version"`
	Description string                  `yaml:"description"`
	Provider    string                  `yaml:"provider"`
	Modules     map[string]ModuleConfig `yaml:"modules"`
	Aliases     map[string]string       `yaml:"aliases"`
}

// ModuleConfig defines a Terraform module configuration
type ModuleConfig struct {
	Source             string                 `yaml:"source"`
	Version            string                 `yaml:"version"`
	ParameterMappings  map[string]string      `yaml:"parameter_mappings"`
	RequiredParameters []string               `yaml:"required_parameters"`
	DefaultValues      map[string]interface{} `yaml:"default_values"`
}

// Helper function
func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// LoadModuleManifest loads module configurations with the following precedence:
// 1. User-specified file (if provided)
// 2. Project-specific file (.harbinger/modules.yaml in the project directory)
// 3. User global file (~/.harbinger/modules.yaml)
// 4. Default built-in configuration

func LoadModuleManifest(projectDir string, userSpecifiedFile string) (*ModuleManifest, error) {
	// Start with built-in defaults
	manifest := getDefaultModuleManifest()

	// Try to load from global user config
	userConfigDir, err := os.UserConfigDir()
	if err == nil {
		globalConfigPath := filepath.Join(userConfigDir, "harbinger", "modules.yaml")
		if _, err := os.Stat(globalConfigPath); err == nil {
			if err := mergeFromFile(globalConfigPath, manifest); err != nil {
				return nil, fmt.Errorf("error loading global config: %w", err)
			}
		}
	}

	// Try to load from project directory
	projectConfigPath := filepath.Join(projectDir, ".harbinger", "modules.yaml")
	if _, err := os.Stat(projectConfigPath); err == nil {
		if err := mergeFromFile(projectConfigPath, manifest); err != nil {
			return nil, fmt.Errorf("error loading project config: %w", err)
		}
	}

	// Finally, load user-specified file if provided
	if userSpecifiedFile != "" {
		if _, err := os.Stat(userSpecifiedFile); err == nil {
			if err := mergeFromFile(userSpecifiedFile, manifest); err != nil {
				return nil, fmt.Errorf("error loading specified config file: %w", err)
			}
		} else {
			return nil, fmt.Errorf("specified config file not found: %s", userSpecifiedFile)
		}
	}

	return manifest, nil
}

// SaveModuleManifestToFile saves a module manifest to a file
func SaveModuleManifestToFile(filePath string, manifest *ModuleManifest) error {
	// Marshal to YAML
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("failed to marshal module manifest: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write module manifest file: %w", err)
	}

	return nil
}

// mergeFromFile loads and merges a module manifest from a file
func mergeFromFile(filePath string, into *ModuleManifest) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var fileManifest ModuleManifest

	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true) // This will error on unknown fields
	if err := decoder.Decode(&fileManifest); err != nil {
		fmt.Printf("Debug: YAML decode error: %v\n", err)
		return err
	}

	if fileManifest.Modules == nil {
		fmt.Println("Debug: Modules field is nil!")
	} else if len(fileManifest.Modules) == 0 {
		fmt.Println("Debug: Modules field is empty (but initialized)!")
	} else {
		fmt.Printf("Debug: Found %d modules in YAML\n", len(fileManifest.Modules))
	}

	yamlStr, _ := yaml.Marshal(fileManifest)
	fmt.Printf("Debug: Parsed YAML structure:\n%s\n", string(yamlStr))

	// Merge modules (overriding existing ones)
	for name, config := range fileManifest.Modules {
		into.Modules[name] = config
	}

	// Merge aliases (overriding existing ones)
	for alias, target := range fileManifest.Aliases {
		into.Aliases[alias] = target
	}

	// Update version and description if specified
	if fileManifest.Version != "" {
		into.Version = fileManifest.Version
	}

	if fileManifest.Description != "" {
		into.Description = fileManifest.Description
	}

	// Update provider if specified
	if fileManifest.Provider != "" {
		into.Provider = fileManifest.Provider
	}

	return nil
}

// getDefaultModuleManifest returns the built-in default module configuration
func GetDefaultModuleManifest() *ModuleManifest {
	return &ModuleManifest{
		Version:     "1.0",
		Description: "Default Harbinger module configuration",
		Provider:    "terraform",
		Modules: map[string]ModuleConfig{
			"aws.s3.Bucket": {
				Source:  "github.com/terraform-aws-modules/terraform-aws-s3-bucket",
				Version: "v3.7.0",
				ParameterMappings: map[string]string{
					"name": "bucket_name",
				},
				RequiredParameters: []string{"name"},
				DefaultValues: map[string]interface{}{
					"acl":                "private",
					"versioning_enabled": false,
				},
			},
			"aws.dynamodb.Table": {
				Source:             "github.com/terraform-aws-modules/terraform-aws-dynamodb-table",
				Version:            "v2.0.0",
				RequiredParameters: []string{"name"},
				DefaultValues: map[string]interface{}{
					"billing_mode": "PAY_PER_REQUEST",
					"hash_key":     "id",
				},
			},
			"aws.lambda.Function": {
				Source:  "github.com/terraform-aws-modules/terraform-aws-lambda",
				Version: "v4.0.0",
				ParameterMappings: map[string]string{
					"name": "function_name",
				},
				RequiredParameters: []string{"name", "runtime"},
				DefaultValues: map[string]interface{}{
					"timeout":     30,
					"memory_size": 128,
				},
			},
		},
		Aliases: map[string]string{
			"s3":       "aws.s3.Bucket",
			"dynamodb": "aws.dynamodb.Table",
			"lambda":   "aws.lambda.Function",
		},
	}
}
func getDefaultModuleManifest() *ModuleManifest {
	return GetDefaultModuleManifest()
}
