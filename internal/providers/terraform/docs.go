package terraform

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// GenerateModuleDocs generates documentation about available modules
func (p *TerraformProvider) GenerateModuleDocs(outputDir string) error {
	registry := p.moduleRegistry.(*DefaultRegistry)

	// Create docs directory
	docsDir := filepath.Join(outputDir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		return fmt.Errorf("failed to create docs directory: %w", err)
	}

	// Create main README
	readmePath := filepath.Join(docsDir, "README.md")
	readme, err := os.Create(readmePath)
	if err != nil {
		return fmt.Errorf("failed to create README.md: %w", err)
	}
	defer readme.Close()

	// Write documentation header
	fmt.Fprintf(readme, "# Terraform Modules\n\n")
	fmt.Fprintf(readme, "This document describes the available Terraform modules for use with Harbinger.\n\n")

	// Get sorted list of resource types
	resourceTypes := make([]string, 0, len(registry.modules))
	for resourceType := range registry.modules {
		resourceTypes = append(resourceTypes, resourceType)
	}
	sort.Strings(resourceTypes)

	// Write table of contents
	fmt.Fprintf(readme, "## Available Modules\n\n")
	for _, resourceType := range resourceTypes {
		nameSlug := strings.ReplaceAll(resourceType, ".", "-")
		fmt.Fprintf(readme, "- [%s](#%s)\n", resourceType, nameSlug)
	}
	fmt.Fprintf(readme, "\n")

	// Write module documentation
	for _, resourceType := range resourceTypes {
		moduleConfig := registry.modules[resourceType]

		fmt.Fprintf(readme, "## %s\n\n", resourceType)
		fmt.Fprintf(readme, "### Source\n\n")
		fmt.Fprintf(readme, "```\n%s\n```\n\n", moduleConfig.GetModuleSource())

		fmt.Fprintf(readme, "### Parameters\n\n")
		fmt.Fprintf(readme, "| Name | Required | Default | Description |\n")
		fmt.Fprintf(readme, "|------|----------|---------|-------------|\n")

		// List required parameters first
		for _, param := range moduleConfig.RequiredParameters {
			mappedName := moduleConfig.MapParameter(param)
			defaultValue := "N/A"
			if val, exists := moduleConfig.DefaultValues[param]; exists {
				defaultValue = fmt.Sprintf("`%v`", val)
			}
			fmt.Fprintf(readme, "| `%s` | Yes | %s | |\n", mappedName, defaultValue)
		}

		// Then list default parameters
		for param, val := range moduleConfig.DefaultValues {
			isRequired := false
			for _, reqParam := range moduleConfig.RequiredParameters {
				if reqParam == param {
					isRequired = true
					break
				}
			}

			if !isRequired {
				mappedName := moduleConfig.MapParameter(param)
				fmt.Fprintf(readme, "| `%s` | No | `%v` | |\n", mappedName, val)
			}
		}

		fmt.Fprintf(readme, "\n### Example\n\n")
		fmt.Fprintf(readme, "```hcl\nmodule \"example_%s\" {\n", resourceTypeToModuleName(resourceType))
		fmt.Fprintf(readme, "  source = \"%s\"\n\n", moduleConfig.GetModuleSource())

		// Example parameters
		for _, param := range moduleConfig.RequiredParameters {
			mappedName := moduleConfig.MapParameter(param)
			exampleValue := "\"example-value\""
			if defaultVal, exists := moduleConfig.DefaultValues[param]; exists {
				exampleValue = formatTerraformValue(defaultVal)
			}
			fmt.Fprintf(readme, "  %s = %s\n", mappedName, exampleValue)
		}

		// Add remaining defaults
		for param, val := range moduleConfig.DefaultValues {
			isRequired := false
			for _, reqParam := range moduleConfig.RequiredParameters {
				if reqParam == param {
					isRequired = true
					break
				}
			}

			if !isRequired {
				mappedName := moduleConfig.MapParameter(param)
				fmt.Fprintf(readme, "  %s = %s\n", mappedName, formatTerraformValue(val))
			}
		}

		fmt.Fprintf(readme, "}\n```\n\n")
	}

	// Generate individual module documentation files
	for _, resourceType := range resourceTypes {
		moduleConfig := registry.modules[resourceType]

		// Create a sanitized filename
		safeFileName := strings.ReplaceAll(resourceType, ".", "-") + ".md"
		modulePath := filepath.Join(docsDir, safeFileName)

		moduleFile, err := os.Create(modulePath)
		if err != nil {
			return fmt.Errorf("failed to create module doc file for %s: %w", resourceType, err)
		}
		defer moduleFile.Close()

		// Write module-specific documentation
		fmt.Fprintf(moduleFile, "# %s\n\n", resourceType)
		fmt.Fprintf(moduleFile, "## Overview\n\n")
		fmt.Fprintf(moduleFile, "This module provides a %s resource.\n\n", strings.ToLower(strings.Split(resourceType, ".")[2]))

		fmt.Fprintf(moduleFile, "## Source\n\n")
		fmt.Fprintf(moduleFile, "```\n%s\n```\n\n", moduleConfig.GetModuleSource())

		fmt.Fprintf(moduleFile, "## Required Parameters\n\n")
		if len(moduleConfig.RequiredParameters) == 0 {
			fmt.Fprintf(moduleFile, "This module has no required parameters with no defaults.\n\n")
		} else {
			for _, param := range moduleConfig.RequiredParameters {
				mappedName := moduleConfig.MapParameter(param)
				if defaultVal, exists := moduleConfig.DefaultValues[param]; exists {
					fmt.Fprintf(moduleFile, "- `%s` (Default: `%v`)\n", mappedName, defaultVal)
				} else {
					fmt.Fprintf(moduleFile, "- `%s` (Required, no default)\n", mappedName)
				}
			}
			fmt.Fprintf(moduleFile, "\n")
		}

		fmt.Fprintf(moduleFile, "## Optional Parameters\n\n")
		hasOptional := false
		for param, val := range moduleConfig.DefaultValues {
			isRequired := false
			for _, reqParam := range moduleConfig.RequiredParameters {
				if reqParam == param {
					isRequired = true
					break
				}
			}

			if !isRequired {
				mappedName := moduleConfig.MapParameter(param)
				fmt.Fprintf(moduleFile, "- `%s` (Default: `%v`)\n", mappedName, val)
				hasOptional = true
			}
		}

		if !hasOptional {
			fmt.Fprintf(moduleFile, "This module has no optional parameters with defaults.\n\n")
		}

		fmt.Fprintf(moduleFile, "\n## Example Usage\n\n")
		fmt.Fprintf(moduleFile, "```hcl\nmodule \"my_%s\" {\n", resourceTypeToModuleName(resourceType))
		fmt.Fprintf(moduleFile, "  source = \"%s\"\n\n", moduleConfig.GetModuleSource())

		// Add example parameters
		for _, param := range moduleConfig.RequiredParameters {
			mappedName := moduleConfig.MapParameter(param)
			exampleValue := "\"example-value\""
			if defaultVal, exists := moduleConfig.DefaultValues[param]; exists {
				exampleValue = formatTerraformValue(defaultVal)
			}
			fmt.Fprintf(moduleFile, "  %s = %s\n", mappedName, exampleValue)
		}

		// Add one or two optional parameters as examples if they exist
		count := 0
		for param, val := range moduleConfig.DefaultValues {
			isRequired := false
			for _, reqParam := range moduleConfig.RequiredParameters {
				if reqParam == param {
					isRequired = true
					break
				}
			}

			if !isRequired && count < 2 {
				mappedName := moduleConfig.MapParameter(param)
				fmt.Fprintf(moduleFile, "  %s = %s\n", mappedName, formatTerraformValue(val))
				count++
			}
		}

		fmt.Fprintf(moduleFile, "}\n```\n\n")

		fmt.Fprintf(moduleFile, "## Outputs\n\n")
		fmt.Fprintf(moduleFile, "The module exposes all outputs from the underlying Terraform module.\n\n")
		fmt.Fprintf(moduleFile, "```hcl\noutput \"my_output\" {\n  value = module.my_%s\n}\n```\n", resourceTypeToModuleName(resourceType))
	}

	// Also generate a sample module configuration file
	configPath := filepath.Join(docsDir, "sample-modules.yaml")
	configFile, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create sample config file: %w", err)
	}
	defer configFile.Close()

	// Write sample config
	fmt.Fprintf(configFile, "# Sample Harbinger Module Configuration\n")
	fmt.Fprintf(configFile, "version: \"1.0\"\n")
	fmt.Fprintf(configFile, "description: \"Sample module configuration file\"\n")
	fmt.Fprintf(configFile, "provider: \"terraform\"\n\n")

	fmt.Fprintf(configFile, "modules:\n")

	// Add a few modules as examples
	for i, resourceType := range resourceTypes {
		if i >= 3 {
			break // Just show 3 examples max
		}

		moduleConfig := registry.modules[resourceType]
		fmt.Fprintf(configFile, "  %s:\n", resourceType)
		fmt.Fprintf(configFile, "    source: \"%s\"\n", moduleConfig.Source)
		fmt.Fprintf(configFile, "    version: \"%s\"\n", moduleConfig.Version)

		if len(moduleConfig.ParameterMappings) > 0 {
			fmt.Fprintf(configFile, "    parameter_mappings:\n")
			for k, v := range moduleConfig.ParameterMappings {
				fmt.Fprintf(configFile, "      %s: \"%s\"\n", k, v)
			}
		}

		if len(moduleConfig.RequiredParameters) > 0 {
			fmt.Fprintf(configFile, "    required_parameters:\n")
			for _, param := range moduleConfig.RequiredParameters {
				fmt.Fprintf(configFile, "      - %s\n", param)
			}
		}

		if len(moduleConfig.DefaultValues) > 0 {
			fmt.Fprintf(configFile, "    default_values:\n")
			for k, v := range moduleConfig.DefaultValues {
				var valueStr string
				switch val := v.(type) {
				case string:
					valueStr = fmt.Sprintf("\"%s\"", val)
				case bool, int, float64:
					valueStr = fmt.Sprintf("%v", val)
				default:
					valueStr = "\"complex-value\""
				}
				fmt.Fprintf(configFile, "      %s: %s\n", k, valueStr)
			}
		}

		fmt.Fprintf(configFile, "\n")
	}

	fmt.Fprintf(configFile, "aliases:\n")
	for k, v := range p.getAliases() {
		fmt.Fprintf(configFile, "  \"%s\": \"%s\"\n", k, v)
	}

	return nil
}

// getAliases returns aliases from the provider config
func (p *TerraformProvider) getAliases() map[string]string {
	if p.config == nil {
		return make(map[string]string)
	}

	if aliases, ok := p.config["aliases"].(map[string]string); ok {
		return aliases
	}

	return make(map[string]string)
}
