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
	fmt.Fprintf(readme, "This document describes the available Terraform modules for use with harbinger.\n\n")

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

	return nil
}
