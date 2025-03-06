package models

// GenerateOptions provides configuration for manifest generation
type GenerateOptions struct {
	// OutputDir is where manifests will be written
	OutputDir string

	// DryRun if true, doesn't write files but validates
	DryRun bool

	// Variables for template substitution
	Variables map[string]interface{}
}
