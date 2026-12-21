package convert

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// StringPointer returns a pointer for a known string, including the empty string.
func StringPointer(v types.String) *string {
	if v.IsUnknown() {
		return nil
	}
	return v.ValueStringPointer()
}

// BoolPointer returns a pointer for a known boolean, including false.
func BoolPointer(v types.Bool) *bool {
	if v.IsUnknown() {
		return nil
	}
	return v.ValueBoolPointer()
}

// FrameworkToRESTStringSet converts known set elements to SDK strings and reports conversion errors.
func FrameworkToRESTStringSet(ctx context.Context, v types.Set, d *diag.Diagnostics) *[]string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	values := []string{}
	d.Append(v.ElementsAs(ctx, &values, false)...)
	return &values
}

// FrameworkToRESTStringList converts known list elements to SDK strings in their configured order.
func FrameworkToRESTStringList(ctx context.Context, v types.List, d *diag.Diagnostics) *[]string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	values := []string{}
	d.Append(v.ElementsAs(ctx, &values, false)...)
	return &values
}

// RESTToFrameworkString maps an SDK string pointer to a nullable Terraform value.
func RESTToFrameworkString(v *string) types.String { return types.StringPointerValue(v) }

// RESTToFrameworkBool maps an SDK bool pointer to a nullable Terraform value.
func RESTToFrameworkBool(v *bool) types.Bool { return types.BoolPointerValue(v) }

// RESTToFrameworkStringSet maps SDK strings to a Terraform set and reports conversion errors.
func RESTToFrameworkStringSet(ctx context.Context, v []string, d *diag.Diagnostics) types.Set {
	set, diags := types.SetValueFrom(ctx, types.StringType, v)
	d.Append(diags...)
	return set
}

// RESTToFrameworkStringList maps SDK strings to an ordered Terraform list and reports conversion errors.
func RESTToFrameworkStringList(ctx context.Context, v []string, d *diag.Diagnostics) types.List {
	list, diags := types.ListValueFrom(ctx, types.StringType, v)
	d.Append(diags...)
	return list
}
