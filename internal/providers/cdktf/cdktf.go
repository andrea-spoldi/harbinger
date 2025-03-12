package cdktf

import (
	"fmt"
	"os"
	"strings"

	"github.com/aws/jsii-runtime-go"
	awsprovider "github.com/cdktf/cdktf-provider-aws-go/aws/v19/provider"
	"github.com/hashicorp/terraform-cdk-go/cdktf"

	"harbinger/internal/models"
	"harbinger/internal/providers"
	"harbinger/internal/providers/cdktf/common"
	"harbinger/internal/providers/cdktf/core"
)

// CDKTFProvider implements the Provider interface using CDKTF
type CDKTFProvider struct {
	moduleRegistry     ModuleRegistry
	coreModuleRegistry *core.ModuleRegistry
	config             map[string]interface{}
	verbose            bool
}

// NewCDKTFProvider creates a new CDKTF provider
func NewCDKTFProvider() *CDKTFProvider {
	return &CDKTFProvider{
		moduleRegistry:     NewModuleRegistry(),
		coreModuleRegistry: core.NewModuleRegistry(),
	}
}

// Name returns the provider name
func (p *CDKTFProvider) Name() string {
	return "cdktf"
}

// Initialize sets up the provider
func (p *CDKTFProvider) Initialize(config map[string]interface{}) error {
	p.config = config

	// Set verbose flag
	if verbose, ok := config["verbose"].(bool); ok {
		p.verbose = verbose
	}

	// Initialize module registries
	p.moduleRegistry = NewModuleRegistry()
	p.coreModuleRegistry = core.NewModuleRegistry()

	// Load from module manifest if provided
	if manifestVal, ok := config["moduleManifest"]; ok {
		if p.verbose {
			fmt.Println("Loading module manifest for CDKTF provider")
		}

		// Try to access the moduleManifest data using type assertion
		if manifest, ok := manifestVal.(map[string]interface{}); ok {
			if modules, ok := manifest["Modules"].(map[string]interface{}); ok {
				for resourceType, moduleData := range modules {
					if moduleMap, ok := moduleData.(map[string]interface{}); ok {
						// Extract module information
						moduleConfig := ModuleConfig{
							Type: resourceType,
						}

						// Extract parameter mappings
						if mappings, ok := moduleMap["ParameterMappings"].(map[string]string); ok {
							moduleConfig.ParameterMappings = mappings
						} else {
							moduleConfig.ParameterMappings = make(map[string]string)
						}

						// Extract required parameters
						if required, ok := moduleMap["RequiredParameters"].([]string); ok {
							moduleConfig.RequiredParameters = required
						} else {
							moduleConfig.RequiredParameters = []string{}
						}

						// Extract default values
						if defaults, ok := moduleMap["DefaultValues"].(map[string]interface{}); ok {
							moduleConfig.DefaultValues = defaults
						} else {
							moduleConfig.DefaultValues = make(map[string]interface{})
						}

						// Register module
						p.moduleRegistry.RegisterModule(resourceType, moduleConfig)
					}
				}
			}
		}
	}

	// Register any external module configuration files
	if configPath, ok := config["config_file"].(string); ok && configPath != "" {
		moduleConfigs, err := LoadModuleConfigFromFile(configPath)
		if err != nil {
			return fmt.Errorf("failed to load module configuration: %w", err)
		}

		for resourceType, moduleConfig := range moduleConfigs {
			p.moduleRegistry.RegisterModule(resourceType, moduleConfig)
		}
	}

	return nil
}

// ValidateComponents checks if components are valid for CDKTF
func (p *CDKTFProvider) ValidateComponents(components []models.ResourceComponent) ([]providers.ValidationError, bool) {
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

// GenerateManifests creates Terraform configuration files using CDKTF
func (p *CDKTFProvider) GenerateManifests(components []models.ResourceComponent, options models.GenerateOptions) error {
	if options.DryRun {
		return nil
	}

	// Ensure output directory exists
	if err := os.MkdirAll(options.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create a new CDKTF app
	app := cdktf.NewApp(&cdktf.AppConfig{
		Outdir: common.StringValue(options.OutputDir),
	})

	// Create a stack
	stackName := "harbinger"
	if project, ok := options.Variables["project"].(string); ok && project != "" {
		stackName = project
	}

	stack := cdktf.NewTerraformStack(app, common.StringValue(stackName))

	// Add AWS provider
	region := "us-east-1"
	if regionVal, ok := options.Variables["region"].(string); ok && regionVal != "" {
		region = regionVal
	}

	awsprovider.NewAwsProvider(stack, common.StringValue("aws"), &awsprovider.AwsProviderConfig{
		Region: jsii.String(region),
	})

	// Prepare common tags
	commonTags := map[string]interface{}{
		"ManagedBy": "harbinger",
	}

	// Add environment and other common tags
	for k, v := range options.Variables {
		if strVal, ok := v.(string); ok {
			commonTags[k] = strVal
		}
	}

	// Process components
	for _, component := range components {
		// Apply common tags to component parameters
		if component.Parameters == nil {
			component.Parameters = make(map[string]interface{})
		}
		component.Parameters["tags"] = commonTags

		// Create a normalized ID
		id := normalizeResourceName(component.Name)

		// First, try to use a core module
		if module, found := p.coreModuleRegistry.GetModule(component.Type); found {
			if p.verbose {
				fmt.Printf("Using core module for component %s of type %s\n", id, component.Type)
			}
			module.GenerateCDKTF(stack, id, component)
			continue
		}

		// Fall back to module registry
		moduleConfig, found := p.moduleRegistry.GetModuleConfig(component.Type)
		if !found {
			return fmt.Errorf("no module configuration found for resource type: %s", component.Type)
		}

		// Merge default values into parameters
		for paramName, defaultValue := range moduleConfig.DefaultValues {
			if _, exists := component.Parameters[paramName]; !exists {
				component.Parameters[paramName] = defaultValue
			}
		}

		// Create the construct
		if moduleConfig.ConstructFactory != nil {
			moduleConfig.ConstructFactory(stack, id, component.Parameters)
		} else if p.verbose {
			fmt.Printf("Warning: No construct factory for %s\n", component.Type)
		}
	}

	// Synthesize the Terraform code
	if p.verbose {
		fmt.Println("Synthesizing Terraform code with CDKTF...")
	}
	app.Synth()

	return nil
}

// GetResourceTypes returns supported resource types
func (p *CDKTFProvider) GetResourceTypes() []string {
	// Collect core types
	coreModules := p.coreModuleRegistry.ListModules()
	types := make([]string, 0, len(coreModules))

	for _, module := range coreModules {
		types = append(types, module.Name())
	}

	// Add external types
	registry := p.moduleRegistry.(*DefaultRegistry)
	for resourceType := range registry.modules {
		// Skip types already in core modules
		found := false
		for _, existingType := range types {
			if existingType == resourceType {
				found = true
				break
			}
		}
		if !found {
			types = append(types, resourceType)
		}
	}

	return types
}

// GetResourceSchema returns the schema for a resource type
func (p *CDKTFProvider) GetResourceSchema(resourceType string) (map[string]interface{}, error) {
	// First try core modules
	if module, found := p.coreModuleRegistry.GetModule(resourceType); found {
		schema := make(map[string]interface{})

		// Add required parameters
		for _, param := range module.RequiredParameters() {
			schema[param] = map[string]interface{}{
				"type":     "string",
				"required": true,
			}
		}

		// Add default values
		for param, value := range module.DefaultParameters() {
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

	// Fall back to external registry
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

// GenerateCoreModuleDocs generates documentation for all core modules
func (p *CDKTFProvider) GenerateCoreModuleDocs() string {
	return core.GenerateModuleDocs()
}

// Helper function to normalize resource names
func normalizeResourceName(name string) string {
	// Replace invalid characters with underscores
	result := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, name)

	// Ensure it starts with a letter or underscore
	if len(result) > 0 && !((result[0] >= 'a' && result[0] <= 'z') || (result[0] >= 'A' && result[0] <= 'Z') || result[0] == '_') {
		result = "_" + result
	}

	return result
}
