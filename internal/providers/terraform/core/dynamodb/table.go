package dynamodb

import (
	"fmt"
	"strings"

	"harbinger/internal/models"
	"harbinger/internal/providers/terraform/common"
)

// TableModule provides DynamoDB table functionality
type TableModule struct {
	// Base implementation
}

// New creates a new DynamoDB table module
func New() *TableModule {
	return &TableModule{}
}

// Name returns the module name
func (m *TableModule) Name() string {
	return "aws.dynamodb.Table"
}

// Description returns the module description
func (m *TableModule) Description() string {
	return "Creates an AWS DynamoDB table with recommended settings"
}

// DefaultParameters returns the default parameter values
func (m *TableModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"billing_mode":  "PAY_PER_REQUEST",
		"hash_key":      "id",
		"range_key":     "",
		"ttl_enabled":   false,
		"ttl_attribute": "",
	}
}

// RequiredParameters returns the required parameters
func (m *TableModule) RequiredParameters() []string {
	return []string{"name", "hash_key"}
}

// Examples returns example annotations
func (m *TableModule) Examples() []string {
	return []string{
		"// @infra:resource dynamodb users-table",
		"// @infra:param name=\"users\"",
		"// @infra:param hash_key=\"user_id\"",
		"// @infra:param billing_mode=\"PROVISIONED\"",
		"// @infra:param read_capacity=5",
		"// @infra:param write_capacity=5",
	}
}

// ValidateParameters validates the provided parameters
func (m *TableModule) ValidateParameters(params map[string]interface{}) []string {
	var errors []string

	// Check required parameters
	for _, required := range m.RequiredParameters() {
		if _, ok := params[required]; !ok {
			errors = append(errors, fmt.Sprintf("parameter '%s' is required for DynamoDB tables", required))
		}
	}

	// Validate billing mode and capacity
	if billingMode, ok := params["billing_mode"].(string); ok {
		if billingMode == "PROVISIONED" {
			// Check for read and write capacity
			if _, ok := params["read_capacity"]; !ok {
				errors = append(errors, "read_capacity is required when billing_mode is PROVISIONED")
			}
			if _, ok := params["write_capacity"]; !ok {
				errors = append(errors, "write_capacity is required when billing_mode is PROVISIONED")
			}
		}
	}

	// Validate TTL settings
	if ttlEnabled, ok := params["ttl_enabled"].(bool); ok && ttlEnabled {
		if ttlAttr, ok := params["ttl_attribute"].(string); !ok || ttlAttr == "" {
			errors = append(errors, "ttl_attribute is required when ttl_enabled is true")
		}
	}

	return errors
}

// GenerateTerraform generates Terraform code for this module
func (m *TableModule) GenerateTerraform(component models.ResourceComponent, indent int) (string, error) {
	var sb strings.Builder

	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Convert to Terraform module
	indentStr := strings.Repeat(" ", indent)
	sb.WriteString(fmt.Sprintf("%smodule \"%s\" {\n", indentStr, common.NormalizeResourceName(component.Name)))
	sb.WriteString(fmt.Sprintf("%s  source  = \"terraform-aws-modules/dynamodb-table/aws\"\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s  version = \"3.2.0\"\n\n", indentStr))

	// Rest of the function remains the same, with core.NormalizeResourceName changed to common.NormalizeResourceName
	// ... (rest of function code)

	return sb.String(), nil
}
