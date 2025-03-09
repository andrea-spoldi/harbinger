package core

import (
	"fmt"
	"strings"

	"harbinger/internal/models"
)

// DynamoDBTableModule provides DynamoDB table functionality
type DynamoDBTableModule struct {
	// Base implementation
}

// NewDynamoDBTableModule creates a new DynamoDB table module
func NewDynamoDBTableModule() *DynamoDBTableModule {
	return &DynamoDBTableModule{}
}

// Name returns the module name
func (m *DynamoDBTableModule) Name() string {
	return "aws.dynamodb.Table"
}

// Description returns the module description
func (m *DynamoDBTableModule) Description() string {
	return "Creates an AWS DynamoDB table with recommended settings"
}

// DefaultParameters returns the default parameter values
func (m *DynamoDBTableModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"billing_mode":  "PAY_PER_REQUEST",
		"hash_key":      "id",
		"range_key":     "",
		"ttl_enabled":   false,
		"ttl_attribute": "",
	}
}

// RequiredParameters returns the required parameters
func (m *DynamoDBTableModule) RequiredParameters() []string {
	return []string{"name", "hash_key"}
}

// Examples returns example annotations
func (m *DynamoDBTableModule) Examples() []string {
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
func (m *DynamoDBTableModule) ValidateParameters(params map[string]interface{}) []string {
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
func (m *DynamoDBTableModule) GenerateTerraform(component models.ResourceComponent, indent int) (string, error) {
	var sb strings.Builder

	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Convert to Terraform module
	indentStr := strings.Repeat(" ", indent)
	sb.WriteString(fmt.Sprintf("%smodule \"%s\" {\n", indentStr, normalizeResourceName(component.Name)))
	sb.WriteString(fmt.Sprintf("%s  source  = \"terraform-aws-modules/dynamodb-table/aws\"\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s  version = \"3.2.0\"\n\n", indentStr))

	// Map our simplified parameters to Terraform module parameters
	tableName, _ := params["name"].(string)
	sb.WriteString(fmt.Sprintf("%s  name = \"%s\"\n", indentStr, tableName))

	// Add hash key
	hashKey, _ := params["hash_key"].(string)
	sb.WriteString(fmt.Sprintf("%s  hash_key = \"%s\"\n", indentStr, hashKey))

	// Add range key if provided
	if rangeKey, ok := params["range_key"].(string); ok && rangeKey != "" {
		sb.WriteString(fmt.Sprintf("%s  range_key = \"%s\"\n", indentStr, rangeKey))
	}

	// Add billing mode and capacity
	billingMode, _ := params["billing_mode"].(string)
	sb.WriteString(fmt.Sprintf("%s  billing_mode = \"%s\"\n", indentStr, billingMode))

	if billingMode == "PROVISIONED" {
		readCapacity, _ := params["read_capacity"].(float64)
		writeCapacity, _ := params["write_capacity"].(float64)
		sb.WriteString(fmt.Sprintf("%s  read_capacity  = %d\n", indentStr, int(readCapacity)))
		sb.WriteString(fmt.Sprintf("%s  write_capacity = %d\n", indentStr, int(writeCapacity)))
	}

	// Add TTL configuration if enabled
	ttlEnabled, _ := params["ttl_enabled"].(bool)
	if ttlEnabled {
		ttlAttr, _ := params["ttl_attribute"].(string)
		sb.WriteString(fmt.Sprintf("%s  ttl_enabled = true\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s  ttl_attribute_name = \"%s\"\n", indentStr, ttlAttr))
	}

	// Add attributes
	sb.WriteString(fmt.Sprintf("%s  attributes = [\n", indentStr))

	// Always add the hash key
	sb.WriteString(fmt.Sprintf("%s    {\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s      name = \"%s\"\n", indentStr, hashKey))
	sb.WriteString(fmt.Sprintf("%s      type = \"S\"\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s    },\n", indentStr))

	// Add range key if provided
	if rangeKey, ok := params["range_key"].(string); ok && rangeKey != "" {
		sb.WriteString(fmt.Sprintf("%s    {\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s      name = \"%s\"\n", indentStr, rangeKey))
		sb.WriteString(fmt.Sprintf("%s      type = \"S\"\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s    },\n", indentStr))
	}

	sb.WriteString(fmt.Sprintf("%s  ]\n", indentStr))

	// Add tags
	sb.WriteString(fmt.Sprintf("%s  tags = local.common_tags\n", indentStr))

	sb.WriteString(fmt.Sprintf("%s}\n", indentStr))

	return sb.String(), nil
}
