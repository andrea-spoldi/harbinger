package core

import (
	"fmt"
	"sort"
	"strings"
)

// GenerateModuleDocs generates documentation for all core modules
func GenerateModuleDocs() string {
	registry := NewModuleRegistry()
	modules := registry.ListModules()

	var sb strings.Builder

	sb.WriteString("# Harbinger CDKTF Core Modules\n\n")
	sb.WriteString("Harbinger provides the following built-in infrastructure modules using CDKTF:\n\n")

	for _, module := range modules {
		sb.WriteString(fmt.Sprintf("## %s\n\n", module.Name()))
		sb.WriteString(fmt.Sprintf("%s\n\n", module.Description()))

		// Parameters
		sb.WriteString("### Parameters\n\n")
		sb.WriteString("| Name | Required | Default | Description |\n")
		sb.WriteString("|------|----------|---------|-------------|\n")

		// Get list of all parameters
		allParams := make(map[string]interface{})
		for k, v := range module.DefaultParameters() {
			allParams[k] = v
		}

		requiredParams := module.RequiredParameters()
		for _, name := range requiredParams {
			if _, ok := allParams[name]; !ok {
				allParams[name] = nil
			}
		}

		// Output parameters in alphabetical order
		paramNames := make([]string, 0, len(allParams))
		for name := range allParams {
			paramNames = append(paramNames, name)
		}
		sort.Strings(paramNames)

		for _, name := range paramNames {
			defaultValue := allParams[name]
			required := "No"
			for _, req := range requiredParams {
				if req == name {
					required = "Yes"
					break
				}
			}

			var defaultStr string
			if defaultValue == nil {
				defaultStr = "-"
			} else {
				defaultStr = fmt.Sprintf("`%v`", defaultValue)
			}

			sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | |\n", name, required, defaultStr))
		}

		sb.WriteString("\n### Examples\n\n")
		sb.WriteString("```go\n")
		for _, example := range module.Examples() {
			sb.WriteString(example + "\n")
		}
		sb.WriteString("```\n\n")
	}

	return sb.String()
}
