package convert

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
)

type object = map[string]any

// obj returns the JSON object or nil if the value has a different shape.
func obj(v any) object { x, _ := v.(object); return x }

// normalized folds case and underscores when matching Terraform names to REST keys.
func normalized(k string) string { return strings.ToLower(strings.ReplaceAll(k, "_", "")) }

// Find matches both snake_case Terraform names and REST names with acronyms.
func Find(m object, key string) (any, bool) {
	if v, ok := m[key]; ok {
		return v, true
	}
	for k, v := range m {
		if normalized(k) == normalized(key) {
			return v, true
		}
	}
	return nil, false
}

var aliases = map[string]string{
	"space_id":                        "space",
	"worker_pool_id":                  "workerPool",
	"parent_space_id":                 "parentSpace",
	"enable_local_preview":            "localPreviewEnabled",
	"enable_sensitive_outputs_upload": "enableSensitiveOutputUpload",
	"every":                           "cronSchedule",
	"at":                              "timestampSchedule",
	"delete_resources":                "shouldDeleteResources",
	"version_number":                  "version",
	"idp_groups":                      "teams",
	"csr":                             "certificateSigningRequest",
	"spacelift_provided":              "infraweaveProvided",
}

// Lookup also handles renamed fields, reference IDs and embedded hooks.
func Lookup(m object, key string) (any, bool) {
	if v, ok := Find(m, key); ok {
		return v, true
	}
	if k := aliases[key]; k != "" {
		if v, ok := Find(m, k); ok {
			if obj(v) != nil {
				return obj(v)["id"], true
			}
			return v, true
		}
	}
	return Find(obj(m["hooks"]), key)
}

// project selects the fields described by the Terraform type and resolves nested REST references.
func project(t tf.Type, v any) any {
	if v == nil {
		return nil
	}
	switch x := t.(type) {
	case tf.Object:
		if obj(v) == nil {
			return v
		}
		out := object{}
		for k, typ := range x.AttributeTypes {
			value, _ := Lookup(obj(v), k)
			out[k] = project(typ, value)
		}
		return out
	case tf.List:
		return elements(x.ElementType, v)
	case tf.Set:
		return elements(x.ElementType, v)
	case tf.Map:
		if obj(v) == nil {
			return v
		}
		out := object{}
		for k, item := range obj(v) {
			out[k] = project(x.ElementType, item)
		}
		return out
	}
	if t.Is(tf.String) && obj(v) != nil {
		return obj(v)["id"]
	}
	return v
}

// elements projects a REST array or singleton object into the requested collection element type.
func elements(t tf.Type, v any) any {
	items, ok := v.([]any)
	if !ok {
		if obj(v) == nil {
			return v
		}
		items = []any{v}
	}
	result := make([]any, len(items))
	for i, item := range items {
		result[i] = project(t, item)
	}
	return result
}

// State keeps the response and conversion diagnostics together for one
// operation. During refresh the remote object can reveal configuration drift.
type State struct {
	Context     context.Context
	Remote      map[string]any
	Refresh     bool
	Diagnostics *diag.Diagnostics
}

// read converts one response field while preserving known plan values and secrets during refresh.
func read[T attr.Value](s State, key string, old T) T {
	ctx := s.Context
	prior, err := old.ToTerraformValue(ctx)
	if err != nil {
		s.Diagnostics.AddError("Cannot read "+key, err.Error())
		return old
	}
	if prior.IsFullyKnown() && !prior.IsNull() &&
		(!s.Refresh || key == "secret" || key == "private_key" || key == "config" || key == "webhook_secret" || key == "webhook_password") {
		return old
	}
	v, found := Lookup(s.Remote, key)
	if !found || v == nil {
		if prior.IsFullyKnown() {
			return old
		}
		v = nil
	}
	if s.Refresh && prior.IsNull() {
		if v == "" || v == false {
			return old
		}
		if items, ok := v.([]any); ok && len(items) == 0 {
			return old
		}
	}
	typ := old.Type(ctx)
	wireType := typ.TerraformType(ctx)
	data, err := json.Marshal(project(wireType, v))
	if err == nil {
		var raw tf.Value
		raw, err = (tfprotov6.DynamicValue{JSON: data}).Unmarshal(wireType)
		if err == nil {
			value, e := typ.ValueFromTerraform(ctx, raw)
			if result, ok := value.(T); ok && e == nil {
				return result
			}
		}
	}
	// Do not include the wire value or decoder error, which can contain secrets.
	s.Diagnostics.AddError("Unexpected REST field type", "Cannot map "+key+" to "+typ.String())
	return old
}

// RESTToFrameworkString maps a REST field to a Terraform string using the current state policy.
func (s State) RESTToFrameworkString(k string, v types.String) types.String { return read(s, k, v) }

// RESTToFrameworkBool maps a REST field to a Terraform bool using the current state policy.
func (s State) RESTToFrameworkBool(k string, v types.Bool) types.Bool { return read(s, k, v) }

// RESTToFrameworkNumber maps a REST field to a Terraform number using the current state policy.
func (s State) RESTToFrameworkNumber(k string, v types.Number) types.Number { return read(s, k, v) }

// RESTToFrameworkList maps a REST field to a Terraform list using the current state policy.
func (s State) RESTToFrameworkList(k string, v types.List) types.List { return read(s, k, v) }

// RESTToFrameworkSet maps a REST field to a Terraform set using the current state policy.
func (s State) RESTToFrameworkSet(k string, v types.Set) types.Set { return read(s, k, v) }

// RESTToFrameworkMap maps a REST field to a Terraform map using the current state policy.
func (s State) RESTToFrameworkMap(k string, v types.Map) types.Map { return read(s, k, v) }

// RESTToFrameworkObject maps a REST field to a Terraform object using the current state policy.
func (s State) RESTToFrameworkObject(k string, v types.Object) types.Object { return read(s, k, v) }
