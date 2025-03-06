package providers

import (
	// Import all provider packages to ensure they're included in the binary
	_ "harbinger/internal/providers/terraform"
	// Add other providers here as you develop them
	// _ "harbinger/internal/providers/crossplane"
)

// init function will be called when the package is imported
func init() {
    // This function doesn't need to do anything - the imports above will
    // trigger the init() functions in each provider package
}
