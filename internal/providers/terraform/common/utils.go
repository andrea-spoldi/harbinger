package common

import (
	"strings"

	"harbinger/internal/models"
)

// Module defines the interface for infrastructure modules
type Module interface {
	Name() string
	Description() string
	DefaultParameters() map[string]interface{}
	RequiredParameters() []string
	ValidateParameters(params map[string]interface{}) []string
	GenerateTerraform(component models.ResourceComponent, indent int) (string, error)
	Examples() []string
}

// NormalizeResourceName converts a component name to a valid Terraform identifier
func NormalizeResourceName(name string) string {
	// Replace non-alphanumeric characters with underscores
	result := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, name)
	return result
}
