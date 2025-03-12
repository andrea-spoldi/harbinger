package dynamodb

import (
	"fmt"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/dynamodbtable"

	"harbinger/internal/models"
	"harbinger/internal/providers/cdktf/common"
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
		"billing_mode": "PAY_PER_REQUEST",
		"hash_key":     "id",
		"range_key":    "",
		"ttl_enabled":  false,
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

	return errors
}

// GenerateCDKTF creates a DynamoDB table with CDKTF
func (m *TableModule) GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct {
	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Extract basic properties
	tableName, _ := params["name"].(string)
	hashKey, _ := params["hash_key"].(string)
	billingMode, _ := params["billing_mode"].(string)
	if billingMode == "" {
		billingMode = "PAY_PER_REQUEST"
	}

	rangeKey, _ := params["range_key"].(string)

	// Create table config
	tableConfig := &dynamodbtable.DynamodbTableConfig{
		Name:        common.StringValue(tableName),
		HashKey:     common.StringValue(hashKey),
		BillingMode: common.StringValue(billingMode),
	}

	// Add range key if specified
	if rangeKey != "" {
		tableConfig.RangeKey = common.StringValue(rangeKey)
	}

	// Add read/write capacity if provisioned
	if billingMode == "PROVISIONED" {
		readCapacity, _ := params["read_capacity"].(float64)
		writeCapacity, _ := params["write_capacity"].(float64)

		if readCapacity <= 0 {
			readCapacity = 5
		}
		if writeCapacity <= 0 {
			writeCapacity = 5
		}

		tableConfig.ReadCapacity = common.NumberValue(readCapacity)
		tableConfig.WriteCapacity = common.NumberValue(writeCapacity)
	}

	// Add attributes
	attributes := []dynamodbtable.DynamodbTableAttribute{
		{
			Name: common.StringValue(hashKey),
			Type: common.StringValue("S"),
		},
	}

	if rangeKey != "" {
		attributes = append(attributes, dynamodbtable.DynamodbTableAttribute{
			Name: common.StringValue(rangeKey),
			Type: common.StringValue("S"),
		})
	}

	tableConfig.Attribute = attributes

	// Extract tags
	tags := make(map[string]*string)
	tags["ManagedBy"] = common.StringValue("harbinger")

	// Add any custom tags
	if tagsMap, ok := params["tags"].(map[string]interface{}); ok {
		for k, v := range tagsMap {
			if strVal, ok := v.(string); ok {
				tags[k] = common.StringValue(strVal)
			}
		}
	}

	tableConfig.Tags = &tags

	// Create the table
	table := dynamodbtable.NewDynamodbTable(scope, common.StringValue(id), tableConfig)

	return table
}
