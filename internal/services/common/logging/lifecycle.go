// Package logging records Terraform lifecycle events through the provider logger.
package logging

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// Operation belongs to one invocation. Provider instances can serve concurrent
// requests for the same type, so identifiers must never be stored on the client.
type Operation struct {
	ctx     context.Context
	action  string
	subject string
	kind    string
}

// operation creates an isolated logging context for a single provider invocation.
func operation(ctx context.Context, kind, name, action string) (context.Context, *Operation) {
	name = constants.ProviderTypePrefix + name
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, action)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, kind)
	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, name)
	return ctx, &Operation{ctx: ctx, action: action, subject: kind + " " + name, kind: kind}
}

// SkipState records that a nil remote response left the Terraform model unchanged.
func SkipState(ctx context.Context, kind, name string) {
	ctx, o := operation(ctx, kind, name, constants.LogActionMapState)
	tflog.Debug(ctx, "Skipping state mapping for "+o.subject+" because the remote object is nil")
}

// Start logs the beginning of a lifecycle or mapping operation.
func Start(ctx context.Context, kind, name, action string) *Operation {
	ctx, o := operation(ctx, kind, name, action)
	switch action {
	case constants.LogActionConstruct:
		tflog.Debug(ctx, "Constructing REST request for "+o.subject)
	case constants.LogActionMapState:
		tflog.Debug(ctx, "Mapping remote state to Terraform state for "+o.subject)
	default:
		tflog.Debug(ctx, "Starting "+action+" method for "+o.subject)
	}
	return o
}

// Target accepts only the Terraform identifier. Credentials, request bodies,
// plans and diagnostic details must never be passed to the logger.
func (o *Operation) Target(id types.String) {
	if !id.IsNull() && !id.IsUnknown() && id.ValueString() != "" {
		o.ctx = tflog.SetField(o.ctx, constants.LogFieldID, id.ValueString())
	}
	if o.action == constants.TfOperationRead && o.kind == constants.LogKindDataSource {
		tflog.Debug(o.ctx, "Found "+o.subject)
	}
}

// Finish is deferred before decoding the request so early failures are covered.
func (o *Operation) Finish(d *diag.Diagnostics) {
	if d.HasError() {
		tflog.Error(
			o.ctx,
			o.action+" failed for "+o.subject,
			map[string]any{constants.LogFieldErrorCount: d.ErrorsCount()},
		)
		return
	}
	switch o.action {
	case constants.LogActionConstruct:
		tflog.Debug(o.ctx, "Finished constructing REST request for "+o.subject)
	case constants.LogActionMapState:
		tflog.Debug(o.ctx, "Finished mapping Terraform state for "+o.subject)
	default:
		tflog.Debug(o.ctx, "Finished "+o.action+" method for "+o.subject)
	}
}

// Context carries this operation's type, action and optional target ID into nested log events.
func (o *Operation) Context() context.Context { return o.ctx }
