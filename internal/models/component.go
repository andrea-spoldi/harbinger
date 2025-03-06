package models

// ResourceComponent represents an infrastructure component
// derived from code annotations
type ResourceComponent struct {
	// Type defines the provider-specific resource type
	Type string

	// Name is a unique identifier for this resource
	Name string

	// Parameters contains configuration for the resource
	Parameters map[string]interface{}

	// DependsOn contains names of resources this resource depends on
	DependsOn []string

	// Annotations contains the raw annotations for reference
	Annotations []string

	// SourceFile contains the file path where this component was defined
	SourceFile string

	// SourceLine contains the line number where this component was defined
	SourceLine int
}
