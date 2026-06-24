package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"harbinger/internal/annotation/parser"
	"harbinger/internal/backstage"
	"harbinger/internal/config"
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
	// Create the root command
	var rootCmd = &cobra.Command{
		Use:   "harbinger",
		Short: "Generate infrastructure from code annotations",
		Long:  `Harbinger transforms code annotations into infrastructure as code, allowing developers to declare infrastructure needs directly in application code.`,
	}

	// Generate command
	var generateCmd = &cobra.Command{
		Use:   "generate",
		Short: "Generate infrastructure manifests",
		Long: `Analyze code for infrastructure annotations and generate corresponding
infrastructure as code manifests.

Harbinger reads annotations in your code that signal infrastructure requirements,
then translates those signals into concrete infrastructure configurations.`,
		Run: runGenerate,
	}

	// Add flags to generate command
	generateCmd.Flags().StringP("project", "p", "./", "Path to the project root directory")
	generateCmd.Flags().StringP("output", "o", "./infrastructure", "Path to the output directory")
	generateCmd.Flags().StringP("provider", "r", "terraform", "Provider (terraform)")
	generateCmd.Flags().StringSliceP("languages", "l", []string{"go"}, "Languages to parse (go, python)")
	generateCmd.Flags().BoolP("dry-run", "d", false, "Perform a dry run without generating files")
	generateCmd.Flags().StringP("environment", "e", "development", "Environment (development, staging, production)")
	generateCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	generateCmd.Flags().StringP("module-config", "m", "", "Path to custom module configuration file (defaults to <project>/.harbinger/modules.yaml)")
	generateCmd.Flags().StringP("source", "s", "annotations", "Component source (annotations, backstage)")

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

	// Docs command
	var docsCmd = &cobra.Command{
		Use:   "docs",
		Short: "Generate documentation",
	}

	// Module docs command
	var moduleDocsCmd = &cobra.Command{
		Use:   "modules",
		Short: "Generate module documentation",
		Run:   runModuleDocs,
	}

	moduleDocsCmd.Flags().StringP("project", "p", "./", "Path to the project root directory")
	moduleDocsCmd.Flags().BoolP("core", "c", false, "Generate documentation for core modules only")
	moduleDocsCmd.Flags().StringP("provider", "r", "terraform", "Provider (terraform)")

	// Init command to generate sample config
	var initCmd = &cobra.Command{
		Use:   "init",
		Short: "Initialize a project with Harbinger configuration",
		Run:   runInit,
	}

	initCmd.Flags().StringP("project", "p", "./", "Path to the project root directory")

	// Add commands to root
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(listProvidersCmd)
	rootCmd.AddCommand(versionCmd)

	// Add docs subcommands
	docsCmd.AddCommand(moduleDocsCmd)
	rootCmd.AddCommand(docsCmd)

	// Add init command
	rootCmd.AddCommand(initCmd)

	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// loadComponents produces the components to generate infrastructure for,
// dispatching on source. For "backstage" it also merges the parsed module
// configs into moduleManifest so the terraform provider can resolve them by
// component type, the same way it resolves annotation-sourced components.
func loadComponents(source, projectPath string, languages []string, aliases map[string]string, verbose bool, moduleManifest *config.ModuleManifest) ([]models.ResourceComponent, error) {
	switch source {
	case "annotations":
		return parser.ParseProject(projectPath, languages, aliases, verbose)
	case "backstage":
		result, err := backstage.ParseProject(projectPath, verbose)
		if err != nil {
			return nil, err
		}
		for resourceType, moduleConfig := range result.ModuleConfigs {
			moduleManifest.Modules[resourceType] = moduleConfig
		}
		return result.Components, nil
	default:
		return nil, fmt.Errorf("unsupported source %q (must be one of: annotations, backstage)", source)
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

	// Get module config path with proper error handling
	moduleConfigPath, err := cmd.Flags().GetString("module-config")
	if err != nil {
		fmt.Printf("Error retrieving module-config flag: %v\n", err)
		os.Exit(1)
	}

	source, err := cmd.Flags().GetString("source")
	if err != nil {
		fmt.Printf("Error retrieving source flag: %v\n", err)
		os.Exit(1)
	}

	// If module config path is not specified, set default based on project path
	if moduleConfigPath == "" {
		moduleConfigPath = filepath.Join(projectPath, ".harbinger", "modules.yaml")
		if verbose {
			fmt.Printf("Debug: Using default module config path: %s\n", moduleConfigPath)
		}
	}

	// Load module configuration
	moduleManifest, err := config.LoadModuleManifest(projectPath, moduleConfigPath)

	if err != nil {
		fmt.Printf("Error loading module configuration: %v\n", err)
		os.Exit(1)
	}

	// Check if provider should be taken from configuration file
	// If the user didn't explicitly set the provider flag, use the one from config
	if !cmd.Flags().Changed("provider") && moduleManifest.Provider != "" {
		providerName = moduleManifest.Provider
		if verbose {
			fmt.Printf("Debug: Using provider from config file: %s\n", providerName)
		}
	}

	// Verbose logging
	if verbose {
		fmt.Printf("Debug: Using provider: %s\n", providerName)
		fmt.Printf("Debug: Scanning languages: %v\n", languages)
		fmt.Printf("Debug: Output directory: %s\n", outputPath)
		fmt.Printf("Debug: Environment: %s\n", environment)
		fmt.Printf("Debug: Module config: %s\n", moduleConfigPath)
		fmt.Printf("Debug: Loaded %d module configurations\n", len(moduleManifest.Modules))
		fmt.Printf("Debug: Loaded %d aliases\n", len(moduleManifest.Aliases))

		// Add detailed module configurations output
		fmt.Println("Debug: Module configurations:")
		for name, module := range moduleManifest.Modules {
			fmt.Printf("  - %s:\n", name)
			fmt.Printf("    Source: %s\n", module.Source)
			fmt.Printf("    Version: %s\n", module.Version)
			fmt.Printf("    Required Parameters: %v\n", module.RequiredParameters)
			fmt.Printf("    Parameter Mappings: %v\n", module.ParameterMappings)
			fmt.Printf("    Default Values: %v\n", module.DefaultValues)
		}

		// Add detailed aliases output
		fmt.Println("Debug: Aliases:")
		for alias, target := range moduleManifest.Aliases {
			fmt.Printf("  - %s -> %s\n", alias, target)
		}
	}

	// Extract aliases from the module manifest
	aliases := moduleManifest.Aliases

	// Parse the project, passing aliases for resolution
	fmt.Printf("Parsing %s using source %q...\n", projectPath, source)
	components, err := loadComponents(source, projectPath, languages, aliases, verbose, moduleManifest)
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

	// Initialize the provider with the module manifest
	providerConfig := map[string]interface{}{
		"moduleManifest": moduleManifest,
		"version":        Version,
		"verbose":        verbose,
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
		"timestamp":   time.Now().Format(time.RFC3339),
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
	fmt.Printf("Harbinger v%s\n", Version)
	fmt.Printf("Build date: %s\n", BuildDate)
	fmt.Printf("Commit: %s\n", CommitSHA)
}

// runModuleDocs handles the module documentation command
func runModuleDocs(cmd *cobra.Command, args []string) {
	// Define default output path
	outputPath, err := cmd.Flags().GetString("output")
	if err != nil || outputPath == "" {
		// Default to current directory if not specified
		outputPath = "./"
	}

	// Load provider name from flags
	providerName, err := cmd.Flags().GetString("provider")
	if err != nil || providerName == "" {
		fmt.Println("Provider name must be specified with the --provider flag")
		os.Exit(1) // Exit if provider name is not specified
	}

	// Load project path and module configuration path
	projectPath, _ := cmd.Flags().GetString("project")
	if projectPath == "" {
		projectPath = "./"
	}

	moduleConfigPath, _ := cmd.Flags().GetString("module-config")

	// Skip core module documentation generation as new logic uses provider-specific docs
	showCore, _ := cmd.Flags().GetBool("core")
	if showCore {
		fmt.Println("The 'core' option is deprecated and ignored when specifying a provider. Use the provider option instead.")
		os.Exit(1)
	}

	// Load module configuration for provider-specific docs
	moduleManifest, err := config.LoadModuleManifest(projectPath, moduleConfigPath)
	if err != nil {
		fmt.Printf("Error loading module configuration: %v\n", err)
		os.Exit(1)
	}

	// Check the specified provider in module manifest if applicable
	if providerName == "" {
		providerName = moduleManifest.Provider
	}

	// Get the appropriate provider
	provider, err := providers.GetProvider(providerName)
	if err != nil {
		fmt.Printf("Error getting provider '%s': %v\n", providerName, err)
		os.Exit(1)
	}

	// Initialize the provider with the module manifest
	providerConfig := map[string]interface{}{
		"moduleManifest": moduleManifest,
	}

	if err := provider.Initialize(providerConfig); err != nil {
		fmt.Printf("Error initializing provider: %v\n", err)
		os.Exit(1)
	}

	// Check if the provider supports documentation generation
	if p, ok := provider.(providers.DocumentationGenerator); ok {
		fmt.Printf("Generating module documentation for %s provider...\n", providerName)
		if err := p.GenerateModuleDocs(outputPath); err != nil {
			fmt.Printf("Error generating documentation: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Documentation generated in %s/docs\n", outputPath)
	} else {
		fmt.Printf("Provider '%s' does not support documentation generation\n", providerName)
		os.Exit(1)
	}
}

// runInit creates a sample configuration for a new project
func runInit(cmd *cobra.Command, args []string) {
	projectPath, _ := cmd.Flags().GetString("project")
	if projectPath == "" {
		projectPath = "./"
	}

	// Create .harbinger directory if it doesn't exist
	configDir := filepath.Join(projectPath, ".harbinger")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Printf("Error creating config directory: %v\n", err)
		os.Exit(1)
	}

	// Create a sample module config file
	configPath := filepath.Join(configDir, "modules.yaml")

	// Check if file already exists
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("Configuration file already exists at %s\n", configPath)
		fmt.Println("To overwrite, remove the file first and run 'harbinger init' again.")
		os.Exit(0)
	}

	// Use the exported function from the config package
	defaultManifest := config.GetDefaultModuleManifest()

	// Save to file
	if err := config.SaveModuleManifestToFile(configPath, defaultManifest); err != nil {
		fmt.Printf("Error saving module configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Initialized Harbinger configuration in %s\n", configDir)
	fmt.Printf("Default module configuration saved to %s\n", configPath)
	fmt.Println("\nYou can now use annotations in your code like:")
	fmt.Println("// @infra:resource s3 my-bucket")
	fmt.Println("// @infra:param name=\"my-application-bucket\"")
	fmt.Println("// @infra:param acl=\"private\"")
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
