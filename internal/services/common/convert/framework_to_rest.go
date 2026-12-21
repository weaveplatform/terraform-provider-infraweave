// Package convert maps Terraform Framework fields to and from REST values.
package convert

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// FrameworkToRESTString preserves an explicit empty string and omits null or unknown values.
func FrameworkToRESTString(v types.String) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueString()
}

// FrameworkToRESTBool preserves an explicit false and omits null or unknown values.
func FrameworkToRESTBool(v types.Bool) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueBool()
}

// FrameworkToRESTNumber encodes a known number as a JSON number without rounding it through float64.
func FrameworkToRESTNumber(v types.Number) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return json.Number(v.ValueBigFloat().Text('f', -1))
}

// FrameworkToRESTList converts a list in order, preserving the distinction between empty and unset.
func FrameworkToRESTList(v types.List) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return sequence(v.Elements())
}

// FrameworkToRESTSet converts a set to a REST array without assigning meaning to element order.
func FrameworkToRESTSet(v types.Set) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return sequence(v.Elements())
}

// FrameworkToRESTMap converts the map values while retaining their original keys.
func FrameworkToRESTMap(v types.Map) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return fields(v.Elements())
}

// FrameworkToRESTObject converts the object's attributes recursively.
func FrameworkToRESTObject(v types.Object) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return fields(v.Attributes())
}

// sequence converts the elements of a known list or set to a JSON array.
func sequence(values []attr.Value) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = field(v)
	}
	return out
}

// fields converts named Framework values into a REST object.
func fields(values map[string]attr.Value) map[string]any {
	out := make(map[string]any, len(values))
	for k, v := range values {
		out[k] = field(v)
	}
	return out
}

// field selects the converter for a nested Framework value.
func field(v attr.Value) any {
	switch x := v.(type) {
	case types.String:
		return FrameworkToRESTString(x)
	case types.Bool:
		return FrameworkToRESTBool(x)
	case types.Number:
		return FrameworkToRESTNumber(x)
	case types.List:
		return FrameworkToRESTList(x)
	case types.Set:
		return FrameworkToRESTSet(x)
	case types.Map:
		return FrameworkToRESTMap(x)
	case types.Object:
		return FrameworkToRESTObject(x)
	}
	return nil
}
