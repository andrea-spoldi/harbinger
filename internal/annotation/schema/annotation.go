package schema

// AnnotationType represents the type of an infrastructure annotation
type AnnotationType string

const (
	// Resource declares a new infrastructure resource
	Resource AnnotationType = "resource"

	// Parameter defines a parameter for a resource
	Parameter AnnotationType = "param"

	// DependsOn specifies a dependency on another resource
	DependsOn AnnotationType = "depends_on"

	// Tag adds a tag to a resource
	Tag AnnotationType = "tag"

	// Description adds a description to a resource
	Description AnnotationType = "description"
)

// AnnotationPrefix is the standard prefix for infrastructure annotations
const AnnotationPrefix = "@infra:"

// Annotation represents a parsed annotation from source code
type Annotation struct {
	// Type of the annotation
	Type AnnotationType

	// Value is the raw value of the annotation
	Value string

	// Line is the line number in the source file
	Line int

	// File is the path to the source file
	File string
}
