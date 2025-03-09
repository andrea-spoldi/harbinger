package common

import (
	"strings"

	"harbinger/internal/models"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// Module defines the interface for infrastructure modules
type Module interface {
	Name() string
	Description() string
	DefaultParameters() map[string]interface{}
	RequiredParameters() []string
	ValidateParameters(params map[string]interface{}) []string
	GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct
	Examples() []string
}

// NormalizeResourceName converts a component name to a valid identifier
func NormalizeResourceName(name string) string {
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

// StringValue converts a Go string to a jsii string pointer
func StringValue(s string) *string {
	return jsii.String(s)
}

// BoolValue converts a Go bool to a jsii bool pointer
func BoolValue(b bool) *bool {
	return jsii.Bool(b)
}

// NumberValue converts a Go number to a jsii number pointer
func NumberValue(n float64) *float64 {
	return jsii.Number(n)
}

// GetCommonTags returns a map of string pointers for common tags
func GetCommonTags(tags map[string]interface{}) map[string]*string {
	result := make(map[string]*string)

	for key, value := range tags {
		if strVal, ok := value.(string); ok {
			result[key] = StringValue(strVal)
		}
	}

	// Add managed-by tag
	result["ManagedBy"] = StringValue("harbinger")

	return result
}
