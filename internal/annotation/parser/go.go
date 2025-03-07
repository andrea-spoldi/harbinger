package parser

import (
	"fmt"
	go_parser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"harbinger/internal/annotation/schema"
)

var (
	// Regex pattern for infrastructure annotations
	// Matches: @infra:resource aws.s3.Bucket
	// Matches: @infra:param name="my-bucket"
	infraAnnotationRegex = regexp.MustCompile(`@infra:(\w+)\s+(.*)`)

	// Regex for parameter key-value pairs
	// Matches: name="my-bucket"
	// Matches: versioning={ enabled = true }
	paramRegex = regexp.MustCompile(`(\w+)=(.+)`)
)

// ParseGoFile parses a Go file and extracts infrastructure annotations
func ParseGoFile(filePath string, verbose bool) ([]schema.Annotation, error) {
	// Read the file content
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	// Parse the Go file
	fset := token.NewFileSet()
	file, err := go_parser.ParseFile(fset, filePath, fileContent, go_parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Go file %s: %w", filePath, err)
	}

	// Extract annotations from comments
	var annotations []schema.Annotation
	// Process all comment groups
	for _, commentGroup := range file.Comments {
		// Process each comment in the group
		for _, comment := range commentGroup.List {
			lineNumber := fset.Position(comment.Pos()).Line

			// Clean up the comment text
			commentText := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			// Check if it's an infrastructure annotation
			if strings.HasPrefix(commentText, schema.AnnotationPrefix) {
				// Extract the annotation content (removing the prefix)
				annotationContent := strings.TrimSpace(commentText)
				fmt.Printf("Debug ---> %+v\n", annotationContent)
				// Parse the annotation
				matches := infraAnnotationRegex.FindStringSubmatch(annotationContent)
				fmt.Printf("Debug ---> %+v\n", matches)
				if len(matches) < 3 {
					continue // Not a valid annotation format
				}

				annotationType := schema.AnnotationType(matches[1])
				annotationValue := strings.TrimSpace(matches[2])

				// Create annotation
				annotation := schema.Annotation{
					Type:  annotationType,
					Value: annotationValue,
					Line:  lineNumber,
					File:  filePath,
				}

				annotations = append(annotations, annotation)
			}
		}
	}

	return annotations, nil
}

// FindGoFiles recursively finds all Go files in a directory
func FindGoFiles(rootDir string) ([]string, error) {
	var goFiles []string

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") {
			return filepath.SkipDir
		}

		// Only process Go files
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".go") {
			goFiles = append(goFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking directory %s: %w", rootDir, err)
	}

	return goFiles, nil
}

// ParseGoProject parses all Go files in a project and extracts annotations
func ParseGoProject(projectPath string, verbose bool) ([]schema.Annotation, error) {
	// Find all Go files
	goFiles, err := FindGoFiles(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to find Go files: %w", err)
	}

	if verbose {
		fmt.Printf("Debug: Found %d Go files to parse\n", len(goFiles))
		for i, file := range goFiles {
			if i < 10 { // Limit the output for very large projects
				fmt.Printf("Debug: Will parse file: %s\n", file)
			} else if i == 10 {
				fmt.Printf("Debug: ... and %d more files\n", len(goFiles)-10)
				break
			}
		}
	}

	// Parse all files and collect annotations
	var allAnnotations []schema.Annotation

	for _, filePath := range goFiles {
		annotations, err := ParseGoFile(filePath, verbose)
		if err != nil {
			// Log the error but continue with other files
			fmt.Printf("Warning: Error parsing %s: %v\n", filePath, err)
			continue
		}

		allAnnotations = append(allAnnotations, annotations...)
	}

	return allAnnotations, nil
}
