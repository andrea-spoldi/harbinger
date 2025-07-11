package hcl

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Converter handles JSON to HCL conversion
type Converter struct {
	// Configuration options can be added here later
}

// NewConverter creates a new JSON to HCL converter
func NewConverter() *Converter {
	return &Converter{}
}

// ConvertFile converts a JSON file to HCL format
func (c *Converter) ConvertFile(jsonPath, hclPath string) error {
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("failed to read JSON file: %w", err)
	}

	hclData, err := c.ConvertBytes(jsonData)
	if err != nil {
		return fmt.Errorf("failed to convert JSON to HCL: %w", err)
	}

	err = os.WriteFile(hclPath, hclData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write HCL file: %w", err)
	}

	return nil
}

// ConvertDirectory converts all .tf.json files in a directory to .tf files
func (c *Converter) ConvertDirectory(dirPath string) error {
	return filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if strings.HasSuffix(path, ".tf.json") {
			hclPath := strings.TrimSuffix(path, ".json")
			if err := c.ConvertFile(path, hclPath); err != nil {
				return fmt.Errorf("failed to convert %s: %w", path, err)
			}
			// Remove the original JSON file after successful conversion
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to remove original JSON file %s: %w", path, err)
			}
		}

		return nil
	})
}

// ConvertBytes converts JSON bytes to HCL format
func (c *Converter) ConvertBytes(jsonData []byte) ([]byte, error) {
	var data map[string]interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	hcl := c.jsonToHCL(data)
	return []byte(hcl), nil
}

// jsonToHCL converts a parsed JSON object to HCL string
func (c *Converter) jsonToHCL(data map[string]interface{}) string {
	var tf strings.Builder

	// Process terraform block first
	if terraform, ok := data["terraform"]; ok {
		tf.WriteString(c.formatTerraformBlock("terraform", "", terraform))
		tf.WriteString("\n\n")
	}

	// Process variable blocks
	if variables, ok := data["variable"].(map[string]interface{}); ok {
		for _, variable := range c.sortKeys(variables) {
			tf.WriteString(c.formatTerraformBlock("variable", variable, variables[variable]))
			tf.WriteString("\n\n")
		}
	}

	// Process provider blocks
	if providers, ok := data["provider"].(map[string]interface{}); ok {
		for _, provider := range c.sortKeys(providers) {
			if instances, ok := providers[provider].([]interface{}); ok {
				for _, instance := range instances {
					tf.WriteString(c.formatTerraformBlock("provider", provider, instance))
					tf.WriteString("\n\n")
				}
			}
		}
	}

	// Process module blocks
	if modules, ok := data["module"].(map[string]interface{}); ok {
		for _, moduleName := range c.sortKeys(modules) {
			moduleData := modules[moduleName].(map[string]interface{})
			// Use uniqueId from metadata if available, otherwise use module name
			uniqueId := moduleName
			if metadata, ok := c.getNestedValue(moduleData, "//", "metadata", "uniqueId"); ok {
				if id, ok := metadata.(string); ok {
					uniqueId = id
				}
			}
			tf.WriteString(c.formatTerraformBlock("module", uniqueId, moduleData))
			tf.WriteString("\n\n")
		}
	}

	// Process resource and data blocks
	for _, blockType := range []string{"resource", "data"} {
		if blocks, ok := data[blockType].(map[string]interface{}); ok {
			c.writeResourceBlocks(&tf, blocks, blockType == "data")
		}
	}

	// Process output blocks
	if outputs, ok := data["output"].(map[string]interface{}); ok {
		for _, output := range c.sortKeys(outputs) {
			tf.WriteString(c.formatTerraformBlock("output", output, outputs[output]))
			tf.WriteString("\n\n")
		}
	}

	// Process locals block
	if locals, ok := data["locals"]; ok {
		tf.WriteString("locals {\n")
		tf.WriteString(c.formatTerraformData(locals, 0))
		tf.WriteString("\n}")
	}

	// Remove trailing newlines
	result := strings.TrimRight(tf.String(), "\n")
	return result
}

// writeResourceBlocks writes resource or data blocks
func (c *Converter) writeResourceBlocks(tf *strings.Builder, blocks map[string]interface{}, isData bool) {
	for _, resourceType := range c.sortKeys(blocks) {
		typeData := blocks[resourceType].(map[string]interface{})
		for _, name := range c.sortKeys(typeData) {
			values := typeData[name]
			blockName := fmt.Sprintf(`"%s" "%s"`, resourceType, name)
			blockType := "resource"
			if isData {
				blockType = "data"
			}
			tf.WriteString(c.formatTerraformBlock(blockType, blockName, values))
			tf.WriteString("\n\n")
		}
	}
}

// formatTerraformBlock formats a terraform block (terraform, resource, etc.)
func (c *Converter) formatTerraformBlock(style, name string, data interface{}) string {
	var tf strings.Builder

	// Handle different block types
	switch style {
	case "terraform", "provider", "module", "output", "variable":
		if style == "terraform" {
			tf.WriteString("terraform {")
		} else {
			tf.WriteString(fmt.Sprintf(`%s "%s" {`, style, name))
		}
		tf.WriteString(c.formatTerraformData(data, 0))
		tf.WriteString("\n}")
	default:
		tf.WriteString(fmt.Sprintf("%s %s {", style, name))
		tf.WriteString(c.formatTerraformData(data, 0))
		tf.WriteString("\n}")
	}

	return tf.String()
}
