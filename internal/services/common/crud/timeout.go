package crud

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Distinguish a provider deadline from Terraform cancelling or timing out the request.
var errOperationTimeout = errors.New("resource operation timed out")

// TimeoutAttribute adapts an existing single nested timeouts block to HandleTimeout.
func TimeoutAttribute(
	block types.Object,
	operation string,
) func(context.Context, time.Duration) (time.Duration, diag.Diagnostics) {
	return func(_ context.Context, fallback time.Duration) (time.Duration, diag.Diagnostics) {
		if block.IsNull() {
			return fallback, nil
		}
		var d diag.Diagnostics
		p := path.Root("timeouts").AtName(operation)
		value, ok := block.Attributes()[operation].(types.String)
		if block.IsUnknown() || !ok || value.IsUnknown() {
			d.AddAttributeError(
				p,
				"Unknown resource timeout",
				fmt.Sprintf("timeouts.%s must be known before the operation starts.", operation),
			)
			return 0, d
		}
		if value.IsNull() {
			return fallback, nil
		}
		duration, err := time.ParseDuration(value.ValueString())
		if err != nil || duration <= 0 {
			d.AddAttributeError(
				p,
				"Invalid resource timeout",
				fmt.Sprintf(
					"Set timeouts.%s to a positive duration such as 30s, 5m or 1h.",
					operation,
				),
			)
			return 0, d
		}
		return duration, nil
	}
}

// HandleTimeout resolves the operation's configured duration or default and
// derives a deadline that cannot extend the caller's remaining time budget.
func HandleTimeout(
	ctx context.Context,
	timeoutFunc func(context.Context, time.Duration) (time.Duration, diag.Diagnostics),
	defaultTimeout time.Duration,
	d *diag.Diagnostics,
) (context.Context, context.CancelFunc) {
	timeout := defaultTimeout
	if timeoutFunc != nil {
		var diags diag.Diagnostics
		timeout, diags = timeoutFunc(ctx, defaultTimeout)
		d.Append(diags...)
	}
	if d.HasError() {
		return ctx, nil
	}
	if err := ctx.Err(); err != nil {
		d.AddError("Resource operation interrupted", err.Error())
		return ctx, nil
	}
	return context.WithTimeoutCause(ctx, timeout, errOperationTimeout)
}
