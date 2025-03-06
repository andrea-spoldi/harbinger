package parser

import (
	"encoding/json"
	"fmt"
	"harbinger/internal/annotation/schema"
	"harbinger/internal/models"
	"strconv"
	"strings"
)

// ProcessAnnotations converts raw annotations into structured ResourceComponents
func ProcessAnnotations(annotations []schema.Annotation) ([]models.ResourceComponent, error) {
	// Group annotations by resource declaration
	resourceGroups := groupAnnotationsByResource(annotations)

	// Process each resource group into a component
	var components []models.ResourceComponent

	for resourceType, group := range resourceGroups {
		// Find the resource annotation
		var resourceAnnotation schema.Annotation
		var resourceName string

		for _, ann := range group {
			if ann.Type == schema.Resource {
				resourceAnnotation = ann
				parts := strings.Fields(ann.Value)
				if len(parts) > 1 {
					resourceType = parts[0]
					resourceName = parts[1]
				} else {
					// Default name based on type if not specified
					resourceName = strings.ToLower(strings.Replace(resourceType, ".", "-", -1))
				}
				break
			}
		}

		// Create a new component
		comp := models.ResourceComponent{
			Type:        resourceType,
			Name:        resourceName,
			Parameters:  make(map[string]interface{}),
			DependsOn:   []string{},
			Annotations: []string{},
			SourceFile:  resourceAnnotation.File,
			SourceLine:  resourceAnnotation.Line,
		}

		// Process other annotations for this resource
		for _, ann := range group {
			// Store raw annotation for reference
			comp.Annotations = append(comp.Annotations, fmt.Sprintf("%s %s", ann.Type, ann.Value))

			switch ann.Type {
			case schema.Parameter:
				// Parse parameter key-value
				matches := paramRegex.FindStringSubmatch(ann.Value)
				if len(matches) < 3 {
					continue
				}

				paramName := matches[1]
				paramValue := parseParameterValue(matches[2])
				comp.Parameters[paramName] = paramValue

			case schema.DependsOn:
				comp.DependsOn = append(comp.DependsOn, ann.Value)

			case schema.Tag:
				// Parse tag key-value
				tagMatches := paramRegex.FindStringSubmatch(ann.Value)
				if len(tagMatches) < 3 {
					continue
				}

				// Initialize tags map if it doesn't exist
				tags, ok := comp.Parameters["tags"].(map[string]interface{})
				if !ok {
					tags = make(map[string]interface{})
					comp.Parameters["tags"] = tags
				}

				tagName := tagMatches[1]
				tagValue := parseParameterValue(tagMatches[2])
				tags[tagName] = tagValue

			case schema.Description:
				comp.Parameters["description"] = ann.Value
			}
		}

		components = append(components, comp)
	}

	return components, nil
}

// parseParameterValue parses complex parameter values like objects and arrays
func parseParameterValue(raw string) interface{} {
	raw = strings.TrimSpace(raw)

	// Check if it's a JSON object or array
	if (strings.HasPrefix(raw, "{") && strings.HasSuffix(raw, "}")) ||
		(strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]")) {
		var result interface{}
		if err := json.Unmarshal([]byte(raw), &result); err == nil {
			return result
		}
	}

	// Check for quoted string
	if strings.HasPrefix(raw, "\"") && strings.HasSuffix(raw, "\"") {
		return raw[1 : len(raw)-1]
	}

	// Check for boolean
	if raw == "true" {
		return true
	}
	if raw == "false" {
		return false
	}

	// Check for number
	if num, err := strconv.ParseFloat(raw, 64); err == nil {
		return num
	}

	// Default to string
	return raw
}

// groupAnnotationsByResource groups annotations by the resource they belong to
func groupAnnotationsByResource(annotations []schema.Annotation) map[string][]schema.Annotation {
	groups := make(map[string][]schema.Annotation)

	// First pass: find all resource declarations
	resourceMap := make(map[int]string) // Maps line number to resource type

	for _, ann := range annotations {
		if ann.Type == schema.Resource {
			parts := strings.Fields(ann.Value)
			resourceType := parts[0]
			resourceMap[ann.Line] = resourceType
			groups[resourceType] = []schema.Annotation{ann}
		}
	}

	// Second pass: assign other annotations to their resource
	for _, ann := range annotations {
		if ann.Type == schema.Resource {
			continue // Already processed
		}

		// Find the closest resource declaration before this annotation
		var closestResource string
		var closestLine int

		for line, resourceType := range resourceMap {
			if line < ann.Line && line > closestLine {
				closestLine = line
				closestResource = resourceType
			}
		}

		// If we found a resource, add this annotation to its group
		if closestResource != "" {
			groups[closestResource] = append(groups[closestResource], ann)
		}
	}

	return groups
}
