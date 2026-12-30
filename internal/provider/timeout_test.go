package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestInvalidOperationTimeout verifies that every supported override is checked before any REST call.
func TestInvalidOperationTimeout(t *testing.T) {
	for _, tc := range []struct{ kind, op string }{
		{"run", "create"},
		{"task", "create"},
		{"stack_destructor", "delete"},
		{"template_deployment", "create"},
		{"template_deployment", "update"},
		{"template_deployment", "delete"},
	} {
		t.Run(tc.kind+"/"+tc.op, func(t *testing.T) {
			ctx := t.Context()
			name := "infraweave_" + tc.kind
			r := configuredResource(t, ctx, name, fixture(t))
			s := resourceSchemas[name]()
			raw, err := tf.ValueFromJSON(
				[]byte(fmt.Sprintf(`{"timeouts":{"%s":"bad"}}`, tc.op)),
				s.Type().TerraformType(ctx),
			)
			if err != nil {
				t.Fatal(err)
			}
			plan := tfsdk.Plan{Schema: s, Raw: raw}
			state := tfsdk.State{Schema: s, Raw: raw}
			var d diag.Diagnostics
			switch tc.op {
			case "create":
				var resp resource.CreateResponse
				r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
				d = resp.Diagnostics
			case "update":
				var resp resource.UpdateResponse
				r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
				d = resp.Diagnostics
			case "delete":
				var resp resource.DeleteResponse
				r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
				d = resp.Diagnostics
			}
			if !d.HasError() || d.Errors()[0].Summary() != "Invalid resource timeout" {
				t.Fatal(d)
			}
		})
	}
}
