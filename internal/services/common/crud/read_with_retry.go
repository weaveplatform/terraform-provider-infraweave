package crud

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

type ReadWithRetryOptions struct {
	MaxRetries                  int
	RetryInterval               time.Duration
	Operation, ResourceTypeName string
	ConsistencyPredicate        func(context.Context, tfsdk.State) bool
}

// DefaultReadWithRetryOptions allows one minute for a write to propagate.
func DefaultReadWithRetryOptions() ReadWithRetryOptions {
	return ReadWithRetryOptions{
		MaxRetries:    constants.DefaultReadMaxRetries,
		RetryInterval: constants.DefaultReadRetryInterval,
	}
}

type StateContainer interface {
	SetReadResponse(*resource.ReadResponse)
}

type (
	CreateResponseContainer struct{ *resource.CreateResponse }
	UpdateResponseContainer struct{ *resource.UpdateResponse }
)

// SetReadResponse commits the successful refresh and any warnings after creation.
func (c *CreateResponseContainer) SetReadResponse(r *resource.ReadResponse) {
	c.State = r.State
	c.Identity = r.Identity
	c.Diagnostics.Append(r.Diagnostics...)
}

// SetReadResponse commits the successful refresh and any warnings after an update.
func (c *UpdateResponseContainer) SetReadResponse(r *resource.ReadResponse) {
	c.State = r.State
	c.Identity = r.Identity
	c.Diagnostics.Append(r.Diagnostics...)
}

type retryOperation struct{}

// RetryOperation distinguishes post-write reads from ordinary refreshes.
func RetryOperation(ctx context.Context) (string, bool) {
	op, ok := ctx.Value(retryOperation{}).(string)
	return op, ok && (op == constants.TfOperationCreate || op == constants.TfOperationUpdate)
}

// AttributesMatchPredicate waits for known, configured attributes to reflect the plan.
func AttributesMatchPredicate(plan tfsdk.Plan) func(context.Context, tfsdk.State) bool {
	var expected map[string]tf.Value
	if plan.Raw.As(&expected) != nil {
		return nil
	}
	return func(_ context.Context, state tfsdk.State) bool {
		var actual map[string]tf.Value
		if state.Raw.As(&actual) != nil {
			return false
		}
		for k, v := range expected {
			if !v.IsNull() && v.IsFullyKnown() && !v.Equal(actual[k]) {
				return false
			}
		}
		return true
	}
}

// ReadWithRetry invokes the resource's Read against the original seed on every attempt.
// Failed reads, stale replicas and removals never overwrite the write identity.
func ReadWithRetry(
	ctx context.Context,
	read func(context.Context, resource.ReadRequest, *resource.ReadResponse),
	req resource.ReadRequest,
	out StateContainer,
	opts ReadWithRetryOptions,
) error {
	ctx, cancel := context.WithTimeout(ctx, constants.DefaultReadRetryTimeout)
	defer cancel()
	ctx = context.WithValue(ctx, retryOperation{}, opts.Operation)
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("retry read: %w", err)
		}
		resp := &resource.ReadResponse{State: req.State}
		if req.Identity != nil {
			identity := *req.Identity
			resp.Identity = &identity
		}
		read(ctx, req, resp)
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("retry read: %w", err)
		}
		reason := "resource is not yet visible"
		if resp.Diagnostics.HasError() {
			for _, d := range resp.Diagnostics.Errors() {
				reason = d.Summary() + ": " + d.Detail()
				if !resterrors.RetryableRead(d) {
					return fmt.Errorf("refresh resource: %w", resterrors.LocalError(reason))
				}
			}
		} else if !resp.State.Raw.IsNull() {
			if opts.ConsistencyPredicate == nil || opts.ConsistencyPredicate(ctx, resp.State) {
				out.SetReadResponse(resp)
				return nil
			}
			reason = "read result does not yet match the planned attributes"
		}
		if attempt >= opts.MaxRetries {
			return fmt.Errorf(
				"%s after %d reads: %w",
				opts.ResourceTypeName,
				attempt+1,
				resterrors.LocalError(reason),
			)
		}
		tflog.Debug(
			ctx,
			"Retrying resource read",
			map[string]any{
				constants.LogFieldOperation: opts.Operation,
				constants.LogFieldTypeName:  opts.ResourceTypeName,
				constants.LogFieldAttempt:   attempt + 1,
			},
		)
		select {
		case <-ctx.Done():
			return fmt.Errorf("retry read: %w", ctx.Err())
		case <-time.After(opts.RetryInterval):
		}
	}
}
