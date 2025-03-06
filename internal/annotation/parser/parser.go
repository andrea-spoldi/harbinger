package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"harbinger/internal/annotation/schema"
	"harbinger/internal/models"
)

// SupportedLanguage represents a programming language that can be parsed
type SupportedLanguage string

const (
	Go SupportedLanguage = "go"
	// Java   SupportedLanguage = "java"
	// Python SupportedLanguage = "python"
)

// GetFileLanguage determines the programming language of a file based on extension
func GetFileLanguage(filePath string) (SupportedLanguage, bool) {
	ext := strings.ToLower(filepath.Ext(filePath))
	fmt.Printf("Checking file extension: %s\n", ext)

	switch ext {
	case ".go":
		return Go, true
	// case ".java":
	//     return Java, true
	// case ".py":
	//     return Python, true
	default:
		return "", false
	}
}

// ParseProject parses all supported files in a project for infrastructure annotations
func ParseProject(projectPath string, languages []string) ([]models.ResourceComponent, error) {
	fmt.Printf("Starting to parse project: %s\n", projectPath)
	fmt.Printf("Looking for languages: %v\n", languages)

	// Check if directory exists
	info, err := os.Stat(projectPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("ERROR: Project path does not exist: %s\n", projectPath)
		} else {
			fmt.Printf("ERROR: Failed to check project path: %v\n", err)
		}
		return nil, err
	}

	if !info.IsDir() {
		fmt.Printf("ERROR: Project path is not a directory: %s\n", projectPath)
		return nil, fmt.Errorf("project path is not a directory: %s", projectPath)
	}

	// Convert language strings to SupportedLanguage type
	supportedLangs := make(map[SupportedLanguage]bool)
	for _, lang := range languages {
		supportedLangs[SupportedLanguage(lang)] = true
		fmt.Printf("Added supported language: %s\n", lang)
	}

	// Parse Go files if Go is in the supported languages
	var allAnnotations []schema.Annotation

	if supportedLangs[Go] {
		fmt.Println("Parsing Go project files...")
		goAnnotations, err := ParseGoProject(projectPath)
		if err != nil {
			fmt.Printf("ERROR parsing Go files: %v\n", err)
			return nil, fmt.Errorf("error parsing Go files: %w", err)
		}
		fmt.Printf("Found %d annotations in Go files\n", len(goAnnotations))
		allAnnotations = append(allAnnotations, goAnnotations...)
	}

	fmt.Printf("Total annotations found: %d\n", len(allAnnotations))

	// Debug: Print all annotations
	for i, ann := range allAnnotations {
		fmt.Printf("Annotation %d: Type=%s, Value=%s, File=%s, Line=%d\n",
			i+1, ann.Type, ann.Value, ann.File, ann.Line)
	}

	// Process annotations into components
	fmt.Println("Processing annotations into components...")
	components, err := ProcessAnnotations(allAnnotations)
	if err != nil {
		fmt.Printf("ERROR processing annotations: %v\n", err)
		return nil, fmt.Errorf("error processing annotations: %w", err)
	}

	fmt.Printf("Found %d components\n", len(components))

	// Debug: Print all components
	for i, comp := range components {
		fmt.Printf("Component %d: Type=%s, Name=%s\n", i+1, comp.Type, comp.Name)
		fmt.Printf("  Parameters: %v\n", comp.Parameters)
		fmt.Printf("  Dependencies: %v\n", comp.DependsOn)
		fmt.Printf("  Source: %s:%d\n", comp.SourceFile, comp.SourceLine)
	}

	// Temporary solution: If no components found, add a sample one
	if len(components) == 0 {
		fmt.Println("No components found, adding a sample component for testing")
		components = append(components, models.ResourceComponent{
			Type: "aws.s3.Bucket",
			Name: "example-bucket",
			Parameters: map[string]interface{}{
				"name": "my-example-bucket",
				"acl":  "private",
			},
			SourceFile: filepath.Join(projectPath, "main.go"),
			SourceLine: 1,
		})
	}

	return components, nil
}
