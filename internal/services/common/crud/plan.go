package crud

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// PlanReplacement handles resources without an update endpoint and identifiers
// embedded in child paths. A parent change cannot be sent to the old path.
func PlanReplacement(
	ctx context.Context,
	b Contract,
	q resource.ModifyPlanRequest,
	r *resource.ModifyPlanResponse,
) {
	if q.State.Raw.IsNull() || q.Plan.Raw.IsNull() {
		return
	}
	var before, after map[string]tf.Value
	if q.State.Raw.As(&before) != nil || q.Plan.Raw.As(&after) != nil {
		r.Diagnostics.AddError("Invalid resource plan", "Cannot read attributes for "+b.Type)
		return
	}
	attrs := q.Plan.Schema.GetAttributes()
	for key, value := range after {
		if !value.IsFullyKnown() || value.Equal(before[key]) || key == constants.AttrID ||
			key == "timeouts" {
			continue
		}
		if a := attrs[key]; a != nil && a.IsComputed() && !a.IsOptional() {
			continue
		}
		replace := b.Update.Name == "" && b.Type != "stack_destructor"
		switch key {
		case constants.AttrStackID,
			constants.AttrContextID,
			constants.AttrModuleID,
			constants.AttrIntegrationID,
			constants.AttrTemplateID,
			constants.AttrStackDependencyID,
			constants.AttrWebhookID,
			constants.AttrRepoID,
			"relative_path",
			"path":
			replace = b.Type != "stack_destructor"
		case "name":
			replace = replace || b.Type == "environment_variable"
		case "key":
			replace = replace || b.Type == "named_webhook_secret_header"
		case constants.AttrDependsOnStackID:
			replace = true
		}
		if replace {
			r.RequiresReplace = append(r.RequiresReplace, path.Root(key))
		}
	}
}
