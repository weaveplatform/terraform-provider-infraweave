package crud

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestHandleTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attrs := map[string]attr.Type{"create": types.StringType}
		block := func(v types.String) types.Object {
			return types.ObjectValueMust(attrs, map[string]attr.Value{"create": v})
		}
		for _, tt := range []struct {
			value types.Object
			want  time.Duration
		}{
			{types.ObjectNull(attrs), time.Minute},
			{block(types.StringNull()), time.Minute},
			{block(types.StringValue("1h30m")), 90 * time.Minute},
			{block(types.StringValue("5s")), 5 * time.Second},
			{block(types.StringValue("-1s")), 0},
			{block(types.StringValue("0")), 0},
			{block(types.StringValue("invalid")), 0},
			{block(types.StringUnknown()), 0},
			{types.ObjectUnknown(attrs), 0},
		} {
			var d diag.Diagnostics
			ctx, cancel := HandleTimeout(
				t.Context(),
				TimeoutAttribute(tt.value, "create"),
				time.Minute,
				&d,
			)
			if tt.want == 0 {
				if cancel != nil || !d.HasError() {
					t.Fatal("invalid timeout accepted", tt.value)
				}
				continue
			}
			if d.HasError() || cancel == nil {
				t.Fatal(d)
			}
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) != tt.want {
				t.Errorf("expected %s, got %s", tt.want, time.Until(deadline))
			}
			cancel()
		}
	})
}

func TestRunWaitDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var d diag.Diagnostics
		parent, stop := context.WithTimeout(t.Context(), time.Second)
		defer stop()
		child, cancel := HandleTimeout(parent, nil, time.Minute, &d)
		defer cancel()
		operation, release := HandleTimeout(t.Context(), nil, time.Second, &d)
		defer release()
		time.Sleep(2 * time.Second)
		c := Client{}
		wait := object{"wait": []any{object{"continue_on_timeout": true}}}
		if err := c.waitRun(child, "run", wait); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("caller deadline was ignored: %v", err)
		}
		if err := c.waitRun(operation, "run", wait); err != nil {
			t.Fatal(err)
		}
		if err := c.waitRun(
			operation,
			"run",
			object{"wait": []any{object{}}},
		); !errors.Is(
			err,
			context.DeadlineExceeded,
		) {
			t.Fatalf("expected operation timeout: %v", err)
		}
	})
}
