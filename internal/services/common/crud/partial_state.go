package crud

import (
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
)

// SetPartialState keeps the identity and known values persistable if Read fails.
// Take the ReadRequest snapshot first so Read can distinguish unknowns from nulls.
func SetPartialState(state *tfsdk.State) diag.Diagnostics {
	raw, err := tf.Transform(state.Raw, func(_ *tf.AttributePath, v tf.Value) (tf.Value, error) {
		if !v.IsKnown() {
			return tf.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
	if err != nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Cannot save partial state", err.Error())}
	}
	state.Raw = raw
	return nil
}
