// Package crud implements shared REST lifecycle operations.
package crud

import "strings"

type object = map[string]any

// obj returns the JSON object or nil if the value has a different shape.
func obj(v any) object { x, _ := v.(object); return x }

// arr returns the JSON array or nil when the value has another type.
func arr(v any) []any { x, _ := v.([]any); return x }

// str returns a string value or the empty string for other JSON types.
func str(v any) string { x, _ := v.(string); return x }

// first returns the first non-empty string among the supplied keys.
func first(m object, keys ...string) string {
	for _, k := range keys {
		if x := str(m[k]); x != "" {
			return x
		}
	}
	return ""
}

// normalized folds case and underscores when matching Terraform names to REST keys.
func normalized(k string) string { return strings.ToLower(strings.ReplaceAll(k, "_", "")) }
