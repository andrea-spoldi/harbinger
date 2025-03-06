package terraform

import (
	"fmt"
	"strings"
)

// ModuleConfig defines a Terraform module configuration
type ModuleConfig struct {
	// Source is the module source URL or path
	Source string

	// Version is the module version to use
	Version string

	// ParameterMappings maps annotation parameters to module variable names
	// If a key is present, the annotation parameter will be renamed to the value when generating the module call
	ParameterMappings map[string]string

	// RequiredParameters are parameters that must be provided
	RequiredParameters []string

	// DefaultValues provides default values for parameters
	DefaultValues map[string]interface{}
}

// DefaultModuleRegistry provides the default mapping from resource types to module configurations
var DefaultModuleRegistry = map[string]ModuleConfig{
	"aws.s3.Bucket": {
		Source:  "github.com/terraform-aws-modules/terraform-aws-s3-bucket",
		Version: "v3.7.0",
		ParameterMappings: map[string]string{
			"name": "bucket_name",
		},
		RequiredParameters: []string{"name"},
		DefaultValues: map[string]interface{}{
			"acl":                "private",
			"versioning_enabled": false,
		},
	},
	"aws.dynamodb.Table": {
		Source:             "github.com/terraform-aws-modules/terraform-aws-dynamodb-table",
		Version:            "v2.0.0",
		RequiredParameters: []string{"name"},
		DefaultValues: map[string]interface{}{
			"billing_mode": "PAY_PER_REQUEST",
			"hash_key":     "id",
		},
	},
	"aws.lambda.Function": {
		Source:  "github.com/terraform-aws-modules/terraform-aws-lambda",
		Version: "v4.0.0",
		ParameterMappings: map[string]string{
			"name": "function_name",
		},
		RequiredParameters: []string{"name", "runtime"},
		DefaultValues: map[string]interface{}{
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

// Converts a resource type to a valid Terraform module name
// Example: aws.s3.Bucket -> aws_s3_bucket
func resourceTypeToModuleName(resourceType string) string {
	parts := strings.Split(resourceType, ".")
	return strings.Join(parts, "_")
}

// Converts a resource name to a valid Terraform identifier
// Example: my-bucket -> my_bucket
func resourceNameToTerraformID(name string) string {
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	return name
}

// GetModuleSource returns the full module source including version
func (c ModuleConfig) GetModuleSource() string {
	if c.Version == "" {
		return c.Source
	}
	return fmt.Sprintf("%s?ref=%s", c.Source, c.Version)
}

// MapParameter maps an annotation parameter name to the corresponding module variable name
func (c ModuleConfig) MapParameter(paramName string) string {
	if mappedName, exists := c.ParameterMappings[paramName]; exists {
		return mappedName
	}
	return paramName
}
