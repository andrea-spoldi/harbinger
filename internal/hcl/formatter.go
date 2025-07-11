package hcl

import (
	"fmt"
	"regexp"
	"strings"
)

// formatTerraformData creates terraform data for inside terraform blocks based on object
func (c *Converter) formatTerraformData(data interface{}, offset int) string {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return ""
	}

	var str strings.Builder
	frontSpace := "\n" + c.matchLength("", offset+2)   // leading space for each line
	nextOffset := len(frontSpace) - 1                  // next offset for recursion
	longestInlineKey := c.getLongestInlineKey(dataMap) // match length target
	sortedKeys := c.sortKeys(dataMap)                  // get sorted keys

	// Handle special block types
	blockWithName := func(kind string, blockData map[string]interface{}) {
		for indexKey := range blockData {
			str.WriteString(fmt.Sprintf(`%s%s "%s" {`, frontSpace, kind, indexKey))
			str.WriteString(c.formatTerraformData(blockData[indexKey], nextOffset))
			str.WriteString(frontSpace + "}")
			break // Only process the first key
		}
	}

	// Process each sorted key
	for _, key := range sortedKeys {
		value := dataMap[key]

		// Skip metadata keys
		if key == "//" {
			continue
		}

		// Handle provisioner blocks
		if key == "provisioner" {
			if provisioners, ok := value.([]interface{}); ok {
				for _, provisioner := range provisioners {
					if provMap, ok := provisioner.(map[string]interface{}); ok {
						blockWithName("provisioner", provMap)
					}
				}
			}
			continue
		}

		// Handle backend blocks within terraform object
		if key == "backend" && !c.isString(value) {
			if backendMap, ok := value.(map[string]interface{}); ok {
				blockWithName("backend", backendMap)
			}
			continue
		}

		// Handle direct values (string, number, boolean, null)
		if c.isDirectValue(value) {
			str.WriteString(fmt.Sprintf("%s%s = %s",
				frontSpace,
				c.matchLength(key, longestInlineKey),
				c.formatDirectValue(value)))
			continue
		}

		// Handle objects
		if objMap, ok := value.(map[string]interface{}); ok {
			equalSign := ""
			if key != "required_providers" {
				equalSign = " ="
			}
			str.WriteString(fmt.Sprintf("%s%s%s {", frontSpace, key, equalSign))
			str.WriteString(c.formatTerraformData(objMap, nextOffset))
			str.WriteString(frontSpace + "}")
			continue
		}

		// Handle arrays of objects (blocks)
		if c.isArrayOfObjects(value) {
			if arr, ok := value.([]interface{}); ok {
				for _, item := range arr {
					str.WriteString(frontSpace + key + " {")
					str.WriteString(c.formatTerraformData(item, offset+2))
					str.WriteString(frontSpace + "}")
				}
			}
			continue
		}

		// Handle simple arrays
		if arr, ok := value.([]interface{}); ok {
			str.WriteString(fmt.Sprintf("%s%s = [", frontSpace, key))
			for i, item := range arr {
				itemSpace := frontSpace + c.matchLength("", 2)
				str.WriteString(itemSpace + c.formatDirectValue(item))
				if i < len(arr)-1 {
					str.WriteString(",")
				}
			}
			str.WriteString(frontSpace + "]")
			continue
		}
	}

	return str.String()
}

// isDirectValue checks if a value is a direct value (string, number, boolean, null)
func (c *Converter) isDirectValue(value interface{}) bool {
	if value == nil {
		return true
	}
	switch value.(type) {
	case string, bool, int, int64, float64:
		return true
	default:
		return false
	}
}

// isString checks if a value is a string
func (c *Converter) isString(value interface{}) bool {
	_, ok := value.(string)
	return ok
}

// formatHCLArray formats arrays with proper HCL syntax for modules
func (c *Converter) formatHCLArray(key string, data []interface{}, offset int) string {
	var str strings.Builder
	frontSpace := "\n" + c.matchLength("", offset+2)

	str.WriteString(fmt.Sprintf("%s%s = [", frontSpace, key))

	for i, item := range data {
		if itemMap, ok := item.(map[string]interface{}); ok {
			str.WriteString(frontSpace + "  {")
			str.WriteString(c.formatTerraformData(itemMap, offset+4))
			str.WriteString(frontSpace + "  }")
		} else {
			str.WriteString(frontSpace + "  " + c.formatDirectValue(item))
		}

		if i < len(data)-1 {
			str.WriteString(",")
		}
	}

	str.WriteString(frontSpace + "]")
	return str.String()
}

// removeTrailingCommas removes trailing commas from the generated HCL
func (c *Converter) removeTrailingCommas(hcl string) string {
	// Remove commas that appear before closing brackets or end of string
	re := regexp.MustCompile(`,(?=\s*[\]\}]|\s*$)`)
	return re.ReplaceAllString(hcl, "")
}
