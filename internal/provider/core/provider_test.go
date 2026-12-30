package core

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

func TestConfigure(t *testing.T) {
	ctx := t.Context()
	p := &InfraweaveProvider{Version: "test"}
	var meta provider.MetadataResponse
	p.Metadata(ctx, provider.MetadataRequest{}, &meta)
	if meta.Version != "test" || meta.TypeName != "infraweave" {
		t.Fatal(meta)
	}
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)
	for _, k := range []string{constants.EnvAPIEndpoint, constants.EnvCTLEndpoint, constants.EnvTerraformEndpoint, constants.EnvAPIKeyID, constants.EnvAPIKeySecret, constants.EnvAPIToken, constants.EnvCTLAPIKey, constants.EnvCTLAPIKeySecret, constants.EnvCTLToken} {
		t.Setenv(k, "")
	}
	for _, tc := range []struct{ name, input, want string }{
		{"missing endpoint", `{}`, "Invalid API endpoint"},
		{"embedded credentials", `{"api_key_endpoint":"https://user@example.com"}`, "Invalid API endpoint"},
		{"missing secret", `{"api_key_endpoint":"https://example.com","api_key_id":"test"}`, "Invalid credentials"},
		{"mixed", `{"api_key_endpoint":"https://example.com","api_key_id":"test","api_token":"fixture"}`, "Invalid credentials"},
		{"key pair", `{"api_key_endpoint":"https://example.com/api/v1/","api_key_id":"test","api_key_secret":"fixture"}`, ""},
		{"environment", `{}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "environment" {
				t.Setenv(constants.EnvAPIEndpoint, "https://example.com")
				t.Setenv(constants.EnvAPIToken, "fixture")
			}
			raw, err := (tfprotov6.DynamicValue{JSON: []byte(tc.input)}).Unmarshal(
				schema.Schema.Type().TerraformType(ctx),
			)
			if err != nil {
				t.Fatal(err)
			}
			var resp provider.ConfigureResponse
			p.Configure(
				ctx,
				provider.ConfigureRequest{Config: tfsdk.Config{Raw: raw, Schema: schema.Schema}},
				&resp,
			)
			if tc.want != "" {
				if !resp.Diagnostics.HasError() ||
					resp.Diagnostics.Errors()[0].Summary() != tc.want ||
					resp.ResourceData != nil {
					t.Fatal(resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() || resp.ResourceData == nil ||
				resp.DataSourceData != resp.ResourceData ||
				resp.ListResourceData != resp.ResourceData {
				t.Fatalf("expected a shared SDK client: %v", resp.Diagnostics)
			}
		})
	}
}

func TestUnknownConfiguration(t *testing.T) {
	ctx := t.Context()
	p := &InfraweaveProvider{}
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)
	typ := schema.Schema.Type().TerraformType(ctx)
	fields := map[string]tf.Value{}
	for k := range typ.(tf.Object).AttributeTypes {
		fields[k] = tf.NewValue(tf.String, nil)
	}
	fields["api_key_endpoint"] = tf.NewValue(tf.String, "https://example.com")
	fields["api_token"] = tf.NewValue(tf.String, tf.UnknownValue)
	for _, raw := range []tf.Value{tf.NewValue(typ, fields), tf.NewValue(typ, tf.UnknownValue)} {
		var resp provider.ConfigureResponse
		p.Configure(
			ctx,
			provider.ConfigureRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: raw}},
			&resp,
		)
		if !resp.Diagnostics.HasError() || resp.ResourceData != nil {
			t.Fatal("unknown configuration created a client")
		}
	}
}
