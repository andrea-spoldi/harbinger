package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"harbinger/internal/annotation/parser"
	"harbinger/internal/models"
	"harbinger/internal/providers"
	"harbinger/internal/providers/terraform"
)

// Version information - could be set during build
var (
	Version   = "0.1.0"
	BuildDate = "unknown"
	CommitSHA = "unknown"
)

func registerProviders() {
	fmt.Println("Registering providers...")

	// Create and register the Terraform provider
	tfProvider := terraform.NewTerraformProvider()
	providers.RegisterProvider("terraform", tfProvider)

	fmt.Println("Terraform provider registered!")
}

func main() {
	registerProviders()
	var rootCmd = &cobra.Command{
		Use:   "harbinger",
		Short: "Parse code and infer infrastructure components",
		Long:  `A tool that parses code annotations and generates infrastructure manifests.`,
	}

	// Generate command
	var generateCmd = &cobra.Command{
		Use:   "generate",
		Short: "Generate infrastructure manifests",
		Run:   runGenerate,
	}

	// Add flags to generate command
	generateCmd.Flags().StringP("project", "p", "./", "Path to the project root directory")
	generateCmd.Flags().StringP("output", "o", "./manifests", "Path to the output directory")
	generateCmd.Flags().StringP("provider", "r", "terraform", "Provider (terraform, crossplane)")
	generateCmd.Flags().StringSliceP("languages", "l", []string{"go"}, "Languages to parse (go, python)")
	generateCmd.Flags().BoolP("dry-run", "d", false, "Perform a dry run without generating files")
	generateCmd.Flags().StringP("environment", "e", "development", "Environment (development, staging, production)")
	generateCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	generateCmd.Flags().StringP("module-config", "m", "", "Path to module configuration file")

	// List providers command
	var listProvidersCmd = &cobra.Command{
		Use:   "list-providers",
		Short: "List available infrastructure providers",
		Run:   runListProviders,
	}

	// Version command
	var versionCmd = &cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run:   runVersion,
	}

	var docsCmd = &cobra.Command{
		Use:   "docs",
		Short: "Generate documentation",
	}

	var moduleDocsCmd = &cobra.Command{
		Use:   "modules",
		Short: "Generate module documentation",
		Run:   runModuleDocs,
	}

	docsCmd.AddCommand(moduleDocsCmd)
	// Add commands to root
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(listProvidersCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(docsCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// runGenerate handles the generate command
func runGenerate(cmd *cobra.Command, args []string) {
	// Get flags with proper error handling
	projectPath, err := cmd.Flags().GetString("project")
	if err != nil {
		fmt.Printf("Error retrieving project flag: %v\n", err)
		os.Exit(1)
	}

	outputPath, err := cmd.Flags().GetString("output")
	if err != nil {
		fmt.Printf("Error retrieving output flag: %v\n", err)
		os.Exit(1)
	}

	providerName, err := cmd.Flags().GetString("provider")
	if err != nil {
		fmt.Printf("Error retrieving provider flag: %v\n", err)
		os.Exit(1)
	}

	languages, err := cmd.Flags().GetStringSlice("languages")
	if err != nil {
		fmt.Printf("Error retrieving languages flag: %v\n", err)
		os.Exit(1)
	}

	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		fmt.Printf("Error retrieving dry-run flag: %v\n", err)
		os.Exit(1)
	}

	environment, err := cmd.Flags().GetString("environment")
	if err != nil {
		fmt.Printf("Error retrieving environment flag: %v\n", err)
		os.Exit(1)
	}

	verbose, err := cmd.Flags().GetBool("verbose")
	if err != nil {
		fmt.Printf("Error retrieving verbose flag: %v\n", err)
		os.Exit(1)
	}

	// Verbose logging
	if verbose {
		fmt.Printf("Debug: Using provider: %s\n", providerName)
		fmt.Printf("Debug: Scanning languages: %v\n", languages)
		fmt.Printf("Debug: Output directory: %s\n", outputPath)
		fmt.Printf("Debug: Environment: %s\n", environment)
	}

	// Parse the project
	fmt.Printf("Parsing %s for infrastructure annotations...\n", projectPath)
	components, err := parser.ParseProject(projectPath, languages)
	if err != nil {
		fmt.Printf("Error parsing project: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d infrastructure components\n", len(components))

	// Get the infrastructure provider
	provider, err := providers.GetProvider(providerName)
	if err != nil {
		fmt.Printf("Error getting provider: %v\n", err)
		os.Exit(1)
	}

	moduleConfigPath, err := cmd.Flags().GetString("module-config")
	if err != nil {
		fmt.Printf("Error retrieving module-config flag: %v\n", err)
		os.Exit(1)
	}

	// Initialize the provider
	providerConfig := map[string]interface{}{
		"version": Version,
		"verbose": verbose,
	}

	if moduleConfigPath != "" {
		providerConfig["config_file"] = moduleConfigPath
	}

	if verbose {
		fmt.Printf("Debug: Initializing provider with config: %v\n", providerConfig)
	}

	if err := provider.Initialize(providerConfig); err != nil {
		fmt.Printf("Error initializing provider: %v\n", err)
		os.Exit(1)
	}

	// Validate components
	if verbose {
		fmt.Println("Debug: Validating components...")
	}

	validationErrors, valid := provider.ValidateComponents(components)
	if !valid {
		fmt.Println("Validation errors:")
		for _, err := range validationErrors {
			fmt.Printf("  - %v\n", err)
		}
		os.Exit(1)
	}

	// Prepare variables for templates
	variables := map[string]interface{}{
		"environment": environment,
		"region":      getDefaultRegion(environment),
		"project":     getProjectName(projectPath),
		"version":     Version,
	}

	if verbose {
		fmt.Printf("Debug: Template variables: %v\n", variables)
	}

	// Generate manifests
	options := models.GenerateOptions{
		OutputDir: outputPath,
		DryRun:    dryRun,
		Variables: variables,
	}

	if dryRun {
		fmt.Println("Dry run - would generate the following components:")
		for i, component := range components {
			fmt.Printf("Component %d: %s (%s)\n", i+1, component.Name, component.Type)
			fmt.Printf("  Parameters:\n")
			for k, v := range component.Parameters {
				fmt.Printf("    %s: %v\n", k, v)
			}
			if len(component.DependsOn) > 0 {
				fmt.Printf("  Dependencies: %v\n", component.DependsOn)
			}
			fmt.Println()
		}
	} else {
		// Create output directory if it doesn't exist
		if err := os.MkdirAll(outputPath, 0755); err != nil {
			fmt.Printf("Error creating output directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Generating infrastructure manifests with %s provider...\n", providerName)
		if err := provider.GenerateManifests(components, options); err != nil {
			fmt.Printf("Error generating manifests: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Successfully generated manifests in %s\n", outputPath)
	}
}

// runListProviders handles the list-providers command
func runListProviders(cmd *cobra.Command, args []string) {
	providers := providers.ListProviders()

	if len(providers) == 0 {
		fmt.Println("No infrastructure providers are registered.")
		return
	}

	fmt.Println("Available infrastructure providers:")
	for i, name := range providers {
		fmt.Printf("  %d. %s\n", i+1, name)
	}

	fmt.Println("\nUse with: harbinger generate --provider <provider-name>")
}

// runVersion handles the version command
func runVersion(cmd *cobra.Command, args []string) {
	fmt.Printf("harbinger v%s\n", Version)
	fmt.Printf("Build date: %s\n", BuildDate)
	fmt.Printf("Commit: %s\n", CommitSHA)
}

// getDefaultRegion returns a default region based on the environment
func getDefaultRegion(environment string) string {
	switch environment {
	case "production":
		return "us-west-2"
	case "staging":
		return "us-east-1"
	default:
		return "us-east-2"
	}
}

// getProjectName extracts a project name from the project path
func getProjectName(projectPath string) string {
	// Simple implementation - use the last directory name as project name
	// In a real implementation, this might look for a project config file
	// or use a more sophisticated approach
	base := projectPath
	if base == "./" || base == "." {
		// If current directory, get the actual directory name
		var err error
		base, err = os.Getwd()
		if err != nil {
			return "my-project" // Default fallback
		}
	}

	// Get the last part of the path
	parts := strings.Split(base, string(os.PathSeparator))
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" {
			return parts[i]
		}
	}
	return "my-project" // Default fallback
}
func runModuleDocs(cmd *cobra.Command, args []string) {
	outputPath, err := cmd.Flags().GetString("output")
	if err != nil {
		fmt.Printf("Error retrieving output flag: %v\n", err)
		os.Exit(1)
	}

	// Create terraform provider
	tfProvider := terraform.NewTerraformProvider()

	// Initialize provider
	if err := tfProvider.Initialize(map[string]interface{}{}); err != nil {
		fmt.Printf("Error initializing provider: %v\n", err)
		os.Exit(1)
	}

	// Generate module docs
	fmt.Println("Generating Terraform module documentation...")
	if err := tfProvider.GenerateModuleDocs(outputPath); err != nil {
		fmt.Printf("Error generating module documentation: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated module documentation in %s/docs\n", outputPath)
}
