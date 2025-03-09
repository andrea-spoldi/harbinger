package terraform

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"harbinger/internal/models"
	"harbinger/internal/providers"
	"harbinger/internal/providers/terraform/core"
)

// TerraformProvider implements the Provider interface for Terraform
type TerraformProvider struct {
	moduleRegistry     ModuleRegistry
	coreModuleRegistry *core.ModuleRegistry
	config             map[string]interface{}
	verbose            bool
	schemaCachePath    string
}

// NewTerraformProvider creates a new Terraform provider
func NewTerraformProvider() *TerraformProvider {
	return &TerraformProvider{
		moduleRegistry: NewModuleRegistry(),
	}
}

// Name returns the provider name
func (p *TerraformProvider) Name() string {
	return "terraform"
}

// getBoolValue safely gets a boolean value from a config map
func getBoolValue(config map[string]interface{}, key string) bool {
	if val, ok := config[key].(bool); ok {
		return val
	}
	return false
}

// Initialize sets up the provider
func (p *TerraformProvider) Initialize(config map[string]interface{}) error {
	p.config = config
	p.verbose = getBoolValue(config, "verbose")

	// Initialize module registries
	p.moduleRegistry = NewModuleRegistry()
	p.coreModuleRegistry = core.NewModuleRegistry()

	// Load from module manifest if provided
	// Load from module manifest if provided
	if manifestVal, ok := config["moduleManifest"]; ok {

		// Try to access the Modules field using reflection
		manifestValue := reflect.ValueOf(manifestVal)
		if manifestValue.Kind() == reflect.Ptr {
			manifestValue = manifestValue.Elem() // Dereference if it's a pointer
		}

		// Check if it has Modules field
		modulesField := manifestValue.FieldByName("Modules")
		if modulesField.IsValid() && modulesField.Kind() == reflect.Map {
			// Iterate over the modules map
			iter := modulesField.MapRange()
			for iter.Next() {
				resourceType := iter.Key().String()
				moduleConfig := iter.Value().Interface()

				// Extract fields from moduleConfig
				moduleValue := reflect.ValueOf(moduleConfig)

				source := ""
				if sourceField := moduleValue.FieldByName("Source"); sourceField.IsValid() {
					source = sourceField.String()
				}

				version := ""
				if versionField := moduleValue.FieldByName("Version"); versionField.IsValid() {
					version = versionField.String()
				}

				// Similar for other fields...

				// Register the module
				p.moduleRegistry.RegisterModule(resourceType, ModuleConfig{
					Source:  source,
					Version: version,
					// Add other fields as needed
				})

				if os.Getenv("HARBINGER_DEBUG") == "true" {
					fmt.Printf("Debug: Registered module %s with source %s\n", resourceType, source)
				}
			}
		}
	}

	// Load module configuration from file if specified
	if configPath, ok := config["config_file"].(string); ok && configPath != "" {
		moduleConfigs, err := LoadModuleConfigFromFile(configPath)
		if err != nil {
			return fmt.Errorf("failed to load module configuration: %w", err)
		}

		for resourceType, moduleConfig := range moduleConfigs {
			p.moduleRegistry.RegisterModule(resourceType, moduleConfig)
		}
	}

	// Allow custom module configurations to be passed directly
	if modulesConfig, ok := config["modules"].(map[string]ModuleConfig); ok {
		for resourceType, moduleConfig := range modulesConfig {
			p.moduleRegistry.RegisterModule(resourceType, moduleConfig)
		}
	}

	return nil
}

// ValidateComponents checks if components are valid for Terraform
func (p *TerraformProvider) ValidateComponents(components []models.ResourceComponent) ([]providers.ValidationError, bool) {
	var errors []providers.ValidationError

	for i := range components {
		component := &components[i]

		// First try core modules
		if module, found := p.coreModuleRegistry.GetModule(component.Type); found {
			validationErrors := module.ValidateParameters(component.Parameters)
			for _, errMsg := range validationErrors {
				errors = append(errors, providers.ValidationError{
					Component: component,
					Message:   errMsg,
				})
			}
			continue
		}

		// Fall back to external module registry
		moduleConfig, found := p.moduleRegistry.GetModuleConfig(component.Type)
		if !found {
			errors = append(errors, providers.ValidationError{
				Component: component,
				Message:   fmt.Sprintf("no module configuration found for resource type: %s", component.Type),
			})
			continue
		}

		// Validate required parameters
		for _, requiredParam := range moduleConfig.RequiredParameters {
			if _, exists := component.Parameters[requiredParam]; !exists {
				// Check if there's a default value
				if _, hasDefault := moduleConfig.DefaultValues[requiredParam]; !hasDefault {
					errors = append(errors, providers.ValidationError{
						Component: component,
						Field:     requiredParam,
						Message:   fmt.Sprintf("required parameter '%s' is missing", requiredParam),
					})
				}
			}
		}
	}

	return errors, len(errors) == 0
}

// GenerateManifests creates Terraform configuration files
func (p *TerraformProvider) GenerateManifests(components []models.ResourceComponent, options models.GenerateOptions) error {
	if options.DryRun {
		return nil
	}

	// Ensure output directory exists
	if err := os.MkdirAll(options.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate main.tf with module calls
	mainTfPath := filepath.Join(options.OutputDir, "main.tf")
	mainFile, err := os.Create(mainTfPath)
	if err != nil {
		return fmt.Errorf("failed to create main.tf: %w", err)
	}
	defer mainFile.Close()

	// Write file header
	fmt.Fprintf(mainFile, "# Generated by harbinger\n\n")

	// Generate locals block for common tags
	fmt.Fprintf(mainFile, "locals {\n")
	fmt.Fprintf(mainFile, "  common_tags = {\n")
	if options.Variables != nil {
		for key, value := range options.Variables {
			fmt.Fprintf(mainFile, "    %s = %s\n", key, formatTerraformValue(value))
		}
	}
	fmt.Fprintf(mainFile, "    ManagedBy = \"harbinger\"\n")
	fmt.Fprintf(mainFile, "  }\n")
	fmt.Fprintf(mainFile, "}\n\n")

	// Generate a module block for each component
	for _, component := range components {
		// First try core modules
		if module, found := p.coreModuleRegistry.GetModule(component.Type); found {
			// Generate Terraform code using the core module
			terraformCode, err := module.GenerateTerraform(component, 0)
			if err != nil {
				return fmt.Errorf("failed to generate Terraform for %s: %w", component.Name, err)
			}

			fmt.Fprint(mainFile, terraformCode)
			fmt.Fprint(mainFile, "\n")
			continue
		}
		moduleConfig, found := p.moduleRegistry.GetModuleConfig(component.Type)
		if !found {
			return fmt.Errorf("no module configuration found for resource type: %s", component.Type)
		}

		moduleName := resourceNameToTerraformID(component.Name)

		fmt.Fprintf(mainFile, "module \"%s\" {\n", moduleName)
		fmt.Fprintf(mainFile, "  source = \"%s\"\n\n", moduleConfig.GetModuleSource())

		// Add parameters
		for paramName, paramValue := range component.Parameters {
			mappedName := moduleConfig.MapParameter(paramName)
			fmt.Fprintf(mainFile, "  %s = %s\n", mappedName, formatTerraformValue(paramValue))
		}

		// Add default values for missing parameters
		for paramName, defaultValue := range moduleConfig.DefaultValues {
			if _, exists := component.Parameters[paramName]; !exists {
				mappedName := moduleConfig.MapParameter(paramName)
				fmt.Fprintf(mainFile, "  %s = %s\n", mappedName, formatTerraformValue(defaultValue))
			}
		}

		// Add common tags
		fmt.Fprintf(mainFile, "\n  tags = local.common_tags\n")

		// Add dependencies if any
		if len(component.DependsOn) > 0 {
			fmt.Fprintf(mainFile, "\n  depends_on = [\n")
			for _, dependency := range component.DependsOn {
				// Format: aws.s3.Bucket:my-bucket -> module.my_bucket
				parts := strings.Split(dependency, ":")
				if len(parts) == 2 {
					depName := resourceNameToTerraformID(parts[1])
					fmt.Fprintf(mainFile, "    module.%s,\n", depName)
				}
			}
			fmt.Fprintf(mainFile, "  ]\n")
		}

		fmt.Fprintf(mainFile, "}\n\n")
	}

	// Generate variables.tf
	varsTfPath := filepath.Join(options.OutputDir, "variables.tf")
	varsFile, err := os.Create(varsTfPath)
	if err != nil {
		return fmt.Errorf("failed to create variables.tf: %w", err)
	}
	defer varsFile.Close()

	// Write variables
	fmt.Fprintf(varsFile, "# Generated by harbinger\n\n")

	// Add common variables
	fmt.Fprintf(varsFile, "variable \"environment\" {\n")
	fmt.Fprintf(varsFile, "  description = \"Deployment environment\"\n")
	fmt.Fprintf(varsFile, "  type        = string\n")
	fmt.Fprintf(varsFile, "  default     = \"development\"\n")
	fmt.Fprintf(varsFile, "}\n\n")

	projectDefault := "my-project" // Default fallback
	if options.Variables != nil {
		if proj, ok := options.Variables["project"]; ok {
			projectDefault = fmt.Sprintf("%v", proj)
		}
	}

	fmt.Fprintf(varsFile, "variable \"project\" {\n")
	fmt.Fprintf(varsFile, "  description = \"Project name\"\n")
	fmt.Fprintf(varsFile, "  type        = string\n")
	fmt.Fprintf(varsFile, "  default     = \"%s\"\n", projectDefault) // Use projectDefault here instead of options.Variables["project"]
	fmt.Fprintf(varsFile, "}\n\n")

	// Generate outputs.tf
	outputsTfPath := filepath.Join(options.OutputDir, "outputs.tf")
	outputsFile, err := os.Create(outputsTfPath)
	if err != nil {
		return fmt.Errorf("failed to create outputs.tf: %w", err)
	}
	defer outputsFile.Close()

	// Write outputs
	fmt.Fprintf(outputsFile, "# Generated by harbinger\n\n")

	// Generate an output for each module
	for _, component := range components {
		moduleName := resourceNameToTerraformID(component.Name)
		fmt.Fprintf(outputsFile, "output \"%s\" {\n", moduleName)
		fmt.Fprintf(outputsFile, "  description = \"Details of the %s resource\"\n", component.Name)
		fmt.Fprintf(outputsFile, "  value       = module.%s\n", moduleName)
		fmt.Fprintf(outputsFile, "}\n\n")
	}

	return nil
}

// GetResourceTypes returns supported resource types
func (p *TerraformProvider) GetResourceTypes() []string {
	registry := p.moduleRegistry.(*DefaultRegistry)
	types := make([]string, 0, len(registry.modules))

	for resourceType := range registry.modules {
		types = append(types, resourceType)
	}

	return types
}

// GetResourceSchema returns the schema for a resource type
func (p *TerraformProvider) GetResourceSchema(resourceType string) (map[string]interface{}, error) {
	moduleConfig, found := p.moduleRegistry.GetModuleConfig(resourceType)
	if !found {
		return nil, fmt.Errorf("no module configuration found for resource type: %s", resourceType)
	}

	schema := make(map[string]interface{})

	// Add all required parameters
	for _, param := range moduleConfig.RequiredParameters {
		schema[param] = map[string]interface{}{
			"type":     "string",
			"required": true,
		}
	}

	// Add default values
	for param, value := range moduleConfig.DefaultValues {
		paramSchema, exists := schema[param].(map[string]interface{})
		if !exists {
			paramSchema = map[string]interface{}{
				"type":     "string",
				"required": false,
			}
		}

		paramSchema["default"] = value
		schema[param] = paramSchema
	}

	return schema, nil
}

// formatTerraformValue formats a value for Terraform syntax
func formatTerraformValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		return fmt.Sprintf(`"%s"`, v)
	case bool:
		return fmt.Sprintf("%t", v)
	case int, int64, float64:
		return fmt.Sprintf("%v", v)
	case []interface{}:
		if len(v) == 0 {
			return "[]"
		}

		items := make([]string, len(v))
		for i, item := range v {
			items[i] = formatTerraformValue(item)
		}

		return fmt.Sprintf("[%s]", strings.Join(items, ", "))

	case map[string]interface{}:
		if len(v) == 0 {
			return "{}"
		}

		result := "{\n"
		for key, val := range v {
			result += fmt.Sprintf("    %s = %s\n", key, formatTerraformValue(val))
		}
		result += "  }"
		return result

	case nil:
		return "null"

	default:
		return fmt.Sprintf(`"%v"`, v)
	}
}

// GenerateCoreModuleDocs generates documentation for all core modules
func GenerateCoreModuleDocs() string {
	return core.GenerateModuleDocs()
}
