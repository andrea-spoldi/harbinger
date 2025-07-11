package cdktf

import (
	"fmt"
	"harbinger/internal/providers/cdktf/core"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// GenerateModuleDocs implements the DocumentationGenerator interface
func (p *CDKTFProvider) GenerateModuleDocs(outputDir string) error {
	// Create docs directory
	docsDir := filepath.Join(outputDir, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		return fmt.Errorf("failed to create docs directory: %w", err)
	}

	// Generate documentation content
	var sb strings.Builder

	sb.WriteString("# Harbinger CDKTF Modules\n\n")
	sb.WriteString("Harbinger provides the following infrastructure modules using CDKTF:\n\n")

	// Get all modules
	coreModules := p.registry.ListModules()

	// Sort modules by name for consistent output
	moduleNames := make([]string, 0, len(coreModules))
	moduleMap := make(map[string]core.Module)

	for _, module := range coreModules {
		moduleNames = append(moduleNames, module.Name())
		moduleMap[module.Name()] = module
	}

	sort.Strings(moduleNames)

	// Build table of contents
	sb.WriteString("## Table of Contents\n\n")
	for _, name := range moduleNames {
		slug := strings.ReplaceAll(name, ".", "-")
		sb.WriteString(fmt.Sprintf("- [%s](#%s)\n", name, slug))
	}
	sb.WriteString("\n")

	// Document each module
	for _, name := range moduleNames {
		module := moduleMap[name]
		sb.WriteString(fmt.Sprintf("## %s\n\n", name))
		sb.WriteString(fmt.Sprintf("%s\n\n", module.Description()))

		// Parameters
		sb.WriteString("### Parameters\n\n")
		sb.WriteString("| Parameter | Required | Default | Description |\n")
		sb.WriteString("|-----------|----------|---------|-------------|\n")

		// Required parameters
		required := make(map[string]bool)
		for _, param := range module.RequiredParameters() {
			required[param] = true
		}

		// Get all parameters
		allParams := module.DefaultParameters()
		for _, param := range module.RequiredParameters() {
			if _, exists := allParams[param]; !exists {
				allParams[param] = nil
			}
		}

		// Sort parameter names
		paramNames := make([]string, 0, len(allParams))
		for name := range allParams {
			paramNames = append(paramNames, name)
		}
		sort.Strings(paramNames)

		// Output parameters
		for _, param := range paramNames {
			isRequired := required[param]
			defaultValue := allParams[param]

			var defaultStr string
			if defaultValue == nil {
				defaultStr = "-"
			} else {
				defaultStr = fmt.Sprintf("`%v`", defaultValue)
			}

			sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | |\n",
				param,
				formatRequired(isRequired),
				defaultStr))
		}

		// Examples
		sb.WriteString("\n### Example\n\n")
		sb.WriteString("```go\n")
		for _, example := range module.Examples() {
			sb.WriteString(example + "\n")
		}
		sb.WriteString("```\n\n")
	}

	// Write markdown file
	docsPath := filepath.Join(docsDir, "cdktf-modules.md")
	if err := os.WriteFile(docsPath, []byte(sb.String()), 0644); err != nil {
		return fmt.Errorf("failed to write documentation file: %w", err)
	}

	// Create provider info file
	providerInfoPath := filepath.Join(docsDir, "cdktf-provider.md")
	infoFile, err := os.Create(providerInfoPath)
	if err != nil {
		return fmt.Errorf("failed to create provider info file: %w", err)
	}
	defer infoFile.Close()

	// Write provider info
	fmt.Fprintf(infoFile, "# CDKTF Provider\n\n")
	fmt.Fprintf(infoFile, "The CDKTF provider allows you to use the Terraform CDK to generate infrastructure-as-code.\n\n")
	fmt.Fprintf(infoFile, "## Overview\n\n")
	fmt.Fprintf(infoFile, "Cloud Development Kit for Terraform (CDKTF) allows you to use familiar programming languages to define and provision infrastructure. This provider integrates CDKTF with Harbinger annotations.\n\n")
	fmt.Fprintf(infoFile, "## Supported Resources\n\n")

	// List all supported resource types
	resourceTypes := p.getResourceTypes()
	sort.Strings(resourceTypes)

	for _, resourceType := range resourceTypes {
		fmt.Fprintf(infoFile, "- `%s`\n", resourceType)
	}

	return nil
}

// getResourceTypes returns supported resource types
func (p *CDKTFProvider) getResourceTypes() []string {
	modules := p.registry.ListModules()
	types := make([]string, 0, len(modules))

	for _, module := range modules {
		types = append(types, module.Name())
	}

	return types
}

func formatRequired(required bool) string {
	if required {
		return "Yes"
	}
	return "No"
}
