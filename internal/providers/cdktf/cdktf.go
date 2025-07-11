package cdktf

import (
	"fmt"
	"os"
	"strings"

	awsprovider "github.com/cdktf/cdktf-provider-aws-go/aws/v19/provider"
	"github.com/hashicorp/terraform-cdk-go/cdktf"

	"harbinger/internal/hcl"
	"harbinger/internal/models"
	"harbinger/internal/providers"
	"harbinger/internal/providers/cdktf/common"
	"harbinger/internal/providers/cdktf/core"
)

// CDKTFProvider implements the Provider interface using CDKTF
type CDKTFProvider struct {
	registry *core.ModuleRegistry
	verbose  bool
	config   map[string]interface{}
}

// NewCDKTFProvider creates a new CDKTF provider
func NewCDKTFProvider() *CDKTFProvider {
	return &CDKTFProvider{
		registry: core.NewModuleRegistry(),
	}
}

// Name returns the provider name
func (p *CDKTFProvider) Name() string {
	return "cdktf"
}

// Initialize sets up the provider with configuration
func (p *CDKTFProvider) Initialize(config map[string]interface{}) error {
	p.config = config
	if verbose, ok := config["verbose"].(bool); ok {
		p.verbose = verbose
	}
	return nil
}

// ValidateComponents validates components against available modules
func (p *CDKTFProvider) ValidateComponents(components []models.ResourceComponent) ([]providers.ValidationError, bool) {
	var errors []providers.ValidationError
	for _, component := range components {
		componentErrors := p.registry.ValidateComponent(component)
		for _, errMsg := range componentErrors {
			errors = append(errors, providers.ValidationError{
				Component: &component,
				Message:   errMsg,
			})
		}
	}
	return errors, len(errors) == 0
}

// GetResourceTypes returns supported resource types
func (p *CDKTFProvider) GetResourceTypes() []string {
	modules := p.registry.ListModules()
	types := make([]string, 0, len(modules))

	for _, module := range modules {
		types = append(types, module.Name())
	}

	return types
}

// GetResourceSchema returns the schema for a resource type
func (p *CDKTFProvider) GetResourceSchema(resourceType string) (map[string]interface{}, error) {
	module, found := p.registry.GetModule(resourceType)
	if !found {
		return nil, fmt.Errorf("no module configuration found for resource type: %s", resourceType)
	}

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
	if projectName, ok := options.Variables["project"].(string); ok {
		stackName = projectName
	}

	stack := cdktf.NewTerraformStack(app, common.StringValue(stackName))

	// Add AWS provider
	awsprovider.NewAwsProvider(stack, common.StringValue("aws"), &awsprovider.AwsProviderConfig{
		Region: common.StringValue("us-east-1"), // Default region
	})

	// Create resources
	for _, component := range components {
		if p.verbose {
			fmt.Printf("Creating component: %s (%s)\n", component.Name, component.Type)
		}

		_, err := p.registry.CreateComponent(stack, component)
		if err != nil {
			return fmt.Errorf("failed to create component %s: %w", component.Name, err)
		}
	}

	if p.verbose {
		fmt.Println("Synthesizing Terraform code with CDKTF...")
	}

	app.Synth()

	// Check if we should convert JSON to HCL
	if shouldConvertToHCL(options) {
		if p.verbose {
			fmt.Println("Converting JSON output to HCL format...")
		}

		converter := hcl.NewConverter()
		if err := converter.ConvertDirectory(options.OutputDir); err != nil {
			return fmt.Errorf("failed to convert JSON to HCL: %w", err)
		}

		if p.verbose {
			fmt.Println("Successfully converted output to HCL format")
		}
	}

	return nil
}

// shouldConvertToHCL determines if JSON output should be converted to HCL
func shouldConvertToHCL(options models.GenerateOptions) bool {
	// Check if HCL output is requested via environment variable or options
	if hclOutput := os.Getenv("HARBINGER_HCL_OUTPUT"); hclOutput != "" {
		return strings.ToLower(hclOutput) == "true"
	}

	// Check if output format is specified in variables
	if outputFormat, ok := options.Variables["output_format"].(string); ok {
		return strings.ToLower(outputFormat) == "hcl"
	}

	// Default to HCL output for better user experience
	return true
}
