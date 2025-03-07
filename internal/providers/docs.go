package providers

// DocumentationGenerator is an interface for providers that can generate documentation
type DocumentationGenerator interface {
	// GenerateModuleDocs generates documentation about available modules.
	// The documentation is written to the specified output directory.
	//
	// Parameters:
	//   - outputDir: The directory where documentation will be generated
	//
	// Returns:
	//   - error: Any error encountered during documentation generation
	GenerateModuleDocs(outputDir string) error
}
