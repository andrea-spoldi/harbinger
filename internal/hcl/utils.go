package hcl

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// sortKeys sorts terraform keys based on the same logic as IBM's implementation
func (c *Converter) sortKeys(data map[string]interface{}) []string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}

	// Remove "//" metadata key if present (move to end)
	filteredKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		if k != "//" {
			filteredKeys = append(filteredKeys, k)
		}
	}

	// Sort keys: simple values first, then objects/arrays
	sort.Slice(filteredKeys, func(i, j int) bool {
		a, b := filteredKeys[i], filteredKeys[j]
		aIsObjOrArr := c.isObjectOrArray(data[a])
		bIsObjOrArr := c.isObjectOrArray(data[b])

		// Both are objects/arrays - maintain order
		if aIsObjOrArr && bIsObjOrArr {
			return false
		}
		// a is object/array, b is not - a comes after
		if aIsObjOrArr {
			return false
		}
		// b is object/array, a is not - a comes first
		if bIsObjOrArr || a == "source" {
			return true
		}
		return false
	})

	return filteredKeys
}

// isObjectOrArray checks if a value is an object or array
func (c *Converter) isObjectOrArray(value interface{}) bool {
	if value == nil {
		return false
	}
	kind := reflect.TypeOf(value).Kind()
	return kind == reflect.Map || kind == reflect.Slice
}

// getNestedValue safely gets a nested value from a map
func (c *Converter) getNestedValue(data map[string]interface{}, keys ...string) (interface{}, bool) {
	current := data
	for i, key := range keys {
		if i == len(keys)-1 {
			// Last key - return the value
			value, ok := current[key]
			return value, ok
		}
		// Intermediate key - must be a map
		if next, ok := current[key].(map[string]interface{}); ok {
			current = next
		} else {
			return nil, false
		}
	}
	return nil, false
}

// getLongestInlineKey gets the longest key length for alignment
func (c *Converter) getLongestInlineKey(data map[string]interface{}) int {
	longest := 0
	for key, value := range data {
		if !c.isObjectOrArray(value) && len(key) > longest {
			longest = len(key)
		}
	}
	return longest
}

// formatDirectValue formats a value that is not an object or array
func (c *Converter) formatDirectValue(value interface{}) string {
	if value == nil {
		return "null"
	}

	switch v := value.(type) {
	case string:
		// Handle Terraform interpolation syntax
		if matched, _ := regexp.MatchString(`^\$\{[^}]+\}$`, v); matched {
			// Remove ${ and } for interpolation
			return strings.TrimSuffix(strings.TrimPrefix(v, "${"), "}")
		}
		return fmt.Sprintf(`"%s"`, v)
	case bool:
		return strconv.FormatBool(v)
	case float64:
		// Check if it's actually an integer
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return fmt.Sprintf(`"%v"`, v)
	}
}

// matchLength adds spaces to a string to match a target length
func (c *Converter) matchLength(str string, length int) string {
	for len(str) < length {
		str += " "
	}
	return str
}

// isArrayOfObjects checks if a value is an array of objects
func (c *Converter) isArrayOfObjects(value interface{}) bool {
	if arr, ok := value.([]interface{}); ok {
		for _, item := range arr {
			if _, ok := item.(map[string]interface{}); !ok {
				return false
			}
		}
		return len(arr) > 0
	}
	return false
}
