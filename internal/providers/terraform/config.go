package terraform

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ModuleConfigFile represents the structure of a module configuration file
type ModuleConfigFile struct {
	Modules map[string]ModuleConfig `yaml:"modules"`
}

// LoadModuleConfigFromFile loads module configurations from a YAML file
func LoadModuleConfigFromFile(filePath string) (map[string]ModuleConfig, error) {
	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return map[string]ModuleConfig{}, nil
		}
		return nil, fmt.Errorf("failed to read module config file: %w", err)
	}

	// Parse YAML
	var config ModuleConfigFile
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse module config file: %w", err)
	}

	return config.Modules, nil
}

// SaveModuleConfigToFile saves module configurations to a YAML file
func SaveModuleConfigToFile(filePath string, modules map[string]ModuleConfig) error {
	config := ModuleConfigFile{
		Modules: modules,
	}

	// Marshal to YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal module config: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write module config file: %w", err)
	}

	return nil
}
