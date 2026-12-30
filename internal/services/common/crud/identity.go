package crud

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// SetIdentity publishes the same ID and route parameters for refresh and list results.
func SetIdentity(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	fields map[string]any,
) diag.Diagnostics {
	var d diag.Diagnostics
	if identity == nil {
		return nil
	}
	for key, attr := range identity.Schema.GetAttributes() {
		required, _ := attr.(interface{ IsRequiredForImport() bool })
		value := types.StringNull()
		if s := str(fields[key]); s != "" {
			value = types.StringValue(s)
		} else if key == constants.AttrID || required != nil && required.IsRequiredForImport() {
			d.AddError("Missing resource identity", "Expected a non-empty "+key+".")
			return d
		}
		d.Append(identity.SetAttribute(ctx, path.Root(key), value)...)
	}
	return d
}

// ImportIdentity seeds the first Read directly from a Terraform query identity.
// String imports continue to use the resource's legacy ID parser.
func ImportIdentity(
	ctx context.Context,
	q resource.ImportStateRequest,
	r *resource.ImportStateResponse,
) bool {
	if q.ID != "" || q.Identity == nil || q.Identity.Raw.IsNull() {
		return false
	}
	for key := range q.Identity.Schema.GetAttributes() {
		var value types.String
		r.Diagnostics.Append(q.Identity.GetAttribute(ctx, path.Root(key), &value)...)
		if !value.IsNull() && !value.IsUnknown() {
			r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root(key), value)...)
		}
	}
	r.Identity = q.Identity
	return true
}
