package cdktf

import (
	"strings"

	"github.com/aws/constructs-go/constructs/v10"
)

// ModuleConfig defines a CDK Terraform module configuration
type ModuleConfig struct {
	// Type is the CDKTF construct type
	Type string

	// ConstructFactory is a function that creates the CDKTF construct
	ConstructFactory func(scope constructs.Construct, id string, props map[string]interface{}) constructs.Construct

	// ParameterMappings maps annotation parameters to CDKTF construct parameter names
	ParameterMappings map[string]string

	// RequiredParameters are parameters that must be provided
	RequiredParameters []string

	// DefaultValues provides default values for parameters
	DefaultValues map[string]interface{}
}

// DefaultModuleRegistry provides the default mapping from resource types to module configurations
var DefaultModuleRegistry = map[string]ModuleConfig{
	"aws.s3.Bucket": {
		Type: "S3Bucket",
		ConstructFactory: func(scope constructs.Construct, id string, props map[string]interface{}) constructs.Construct {
			// This is a placeholder - the actual implementation is in core modules
			return nil
		},
		ParameterMappings: map[string]string{
			"name": "bucket",
		},
		RequiredParameters: []string{"name"},
		DefaultValues: map[string]interface{}{
			"acl":                "private",
			"versioning_enabled": false,
		},
	},
	"aws.dynamodb.Table": {
		Type: "DynamoDBTable",
		ConstructFactory: func(scope constructs.Construct, id string, props map[string]interface{}) constructs.Construct {
			// This is a placeholder - the actual implementation is in core modules
			return nil
		},
		RequiredParameters: []string{"name", "hash_key"},
		DefaultValues: map[string]interface{}{
			"billing_mode": "PAY_PER_REQUEST",
			"hash_key":     "id",
		},
	},
	"aws.lambda.Function": {
		Type: "LambdaFunction",
		ConstructFactory: func(scope constructs.Construct, id string, props map[string]interface{}) constructs.Construct {
			// This is a placeholder - the actual implementation is in core modules
			return nil
		},
		ParameterMappings: map[string]string{
			"name": "function_name",
		},
		RequiredParameters: []string{"name"},
		DefaultValues: map[string]interface{}{
			"runtime":     "nodejs14.x",
			"timeout":     30,
			"memory_size": 128,
		},
	},
}

// ModuleRegistry manages module configurations
type ModuleRegistry interface {
	// GetModuleConfig returns the module configuration for a resource type
	GetModuleConfig(resourceType string) (ModuleConfig, bool)

	// RegisterModule adds or updates a module configuration
	RegisterModule(resourceType string, config ModuleConfig)
}

// DefaultRegistry is the default implementation of ModuleRegistry
type DefaultRegistry struct {
	modules map[string]ModuleConfig
}

// NewModuleRegistry creates a new module registry
func NewModuleRegistry() ModuleRegistry {
	return &DefaultRegistry{
		modules: DefaultModuleRegistry,
	}
}

// GetModuleConfig returns the module configuration for a resource type
func (r *DefaultRegistry) GetModuleConfig(resourceType string) (ModuleConfig, bool) {
	config, found := r.modules[resourceType]
	return config, found
}

// RegisterModule adds or updates a module configuration
func (r *DefaultRegistry) RegisterModule(resourceType string, config ModuleConfig) {
	r.modules[resourceType] = config
}

// Helper to convert resource types to valid IDs
func resourceTypeToID(resourceType string) string {
	parts := strings.Split(resourceType, ".")
	if len(parts) > 2 {
		return strings.ToLower(parts[len(parts)-1])
	}
	return strings.ToLower(resourceType)
}

// MapParameter maps an annotation parameter name to the corresponding module variable name
func (c ModuleConfig) MapParameter(paramName string) string {
	if mappedName, exists := c.ParameterMappings[paramName]; exists {
		return mappedName
	}
	return paramName
}
