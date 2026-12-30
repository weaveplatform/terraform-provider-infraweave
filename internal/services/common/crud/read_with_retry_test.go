package crud

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"

	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

func TestReadWithRetryStatuses(t *testing.T) {
	for _, code := range []int{202, 400, 401, 403, 404, 405, 408, 409, 410, 412, 422, 423, 429, 500, 501, 502, 503, 504} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			seed := tfsdk.State{Raw: tf.NewValue(tf.String, "seed")}
			out := &resource.CreateResponse{State: seed}
			calls := 0
			read := func(ctx context.Context, req resource.ReadRequest, r *resource.ReadResponse) {
				calls++
				if !req.State.Raw.Equal(seed.Raw) || !r.State.Raw.Equal(seed.Raw) {
					t.Fatal("retry did not start from seed")
				}
				if calls == 1 {
					r.State.Raw = tf.NewValue(tf.String, nil)
					operation, _ := RetryOperation(ctx)
					resterrors.HandleRESTError(ctx, resterrors.StatusError(code), r, operation, nil)
					return
				}
				r.State.Raw = tf.NewValue(tf.String, "fresh")
				r.Diagnostics.AddWarning("read warning", "retained")
			}
			err := ReadWithRetry(
				t.Context(),
				read,
				resource.ReadRequest{State: seed},
				&CreateResponseContainer{out},
				ReadWithRetryOptions{Operation: "Create", MaxRetries: 1},
			)
			switch code {
			case 400, 401, 403, 405, 410, 412, 422, 501:
				if err == nil || calls != 1 || !out.State.Raw.Equal(seed.Raw) {
					t.Fatal(err, calls, out.State.Raw)
				}
			default:
				if err != nil || calls != 2 ||
					!out.State.Raw.Equal(tf.NewValue(tf.String, "fresh")) ||
					len(out.Diagnostics) != 1 {
					t.Fatal(err, calls, out.State.Raw)
				}
			}
		})
	}
}

func TestMissingAfterWrite(t *testing.T) {
	seed := tfsdk.State{Raw: tf.NewValue(tf.String, "allocated")}
	out := &resource.UpdateResponse{State: seed}
	calls := 0
	read := func(ctx context.Context, _ resource.ReadRequest, r *resource.ReadResponse) {
		calls++
		operation, _ := RetryOperation(ctx)
		resterrors.HandleRESTError(ctx, resterrors.ErrNotFound, r, operation, nil)
	}
	err := ReadWithRetry(
		t.Context(),
		read,
		resource.ReadRequest{State: seed},
		&UpdateResponseContainer{out},
		ReadWithRetryOptions{Operation: "Update", MaxRetries: 2},
	)
	if err == nil || calls != 3 || !out.State.Raw.Equal(seed.Raw) {
		t.Fatal(err, calls, out.State.Raw)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err = ReadWithRetry(
		ctx,
		func(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
			read(ctx, q, r)
			cancel()
		},
		resource.ReadRequest{State: seed},
		&UpdateResponseContainer{out},
		ReadWithRetryOptions{Operation: "Update", MaxRetries: 2, RetryInterval: time.Minute},
	)
	if !errors.Is(err, context.Canceled) || calls != 4 {
		t.Fatal(err, calls)
	}
}

func TestPartialState(t *testing.T) {
	typ := tf.Object{AttributeTypes: map[string]tf.Type{"id": tf.String, "slug": tf.String}}
	state := tfsdk.State{
		Raw: tf.NewValue(
			typ,
			map[string]tf.Value{
				"id":   tf.NewValue(tf.String, "saved"),
				"slug": tf.NewValue(tf.String, tf.UnknownValue),
			},
		),
	}
	snapshot := state
	if d := SetPartialState(&state); d.HasError() {
		t.Fatal(d)
	}
	var fields map[string]tf.Value
	if state.Raw.As(&fields) != nil || !fields["slug"].IsNull() ||
		!fields["id"].Equal(tf.NewValue(tf.String, "saved")) ||
		snapshot.Raw.IsFullyKnown() {
		t.Fatal(state.Raw, snapshot.Raw)
	}
}
