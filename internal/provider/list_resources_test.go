package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestListIdentityImport exercises discovery, identity import and the managed Read path.
func TestListIdentityImport(t *testing.T) {
	for _, tt := range []struct {
		name, config, id string
		requests         []exchange
	}{
		{"role", `{"name":"Reader"}`, "role1", []exchange{
			{method: "GET", url: "/roles", response: `{"items":[{"id":"other","name":"Writer"}],"nextCursor":"a/b"}`},
			{method: "GET", url: "/roles?cursor=a%2Fb", response: `{"items":[{"id":"role1","name":"Reader"}],"nextCursor":"unused"}`},
			{method: "GET", url: "/roles/role1", response: `{"id":"role1","name":"Reader"}`},
		}},
		{"scheduled_run", `{"stack_id":"sample"}`, "sample/s1", []exchange{
			{method: "GET", url: "/stacks/sample", response: `{"scheduledRuns":[{"id":"s1"}]}`},
			{method: "GET", url: "/stacks/sample/scheduled-run?id=s1", response: `{"id":"s1"}`},
		}},
		{"mounted_file", `{"context_id":"ctx"}`, "context/ctx/etc/test", []exchange{
			{method: "GET", url: "/contexts/ctx", response: `{"config":[{"type":"ENVIRONMENT_VARIABLE","id":"skip"},{"type":"FILE_MOUNT","id":"etc/test"}]}`},
			{method: "GET", url: "/contexts/ctx/config-element?id=etc%2Ftest", response: `{"type":"FILE_MOUNT","id":"etc/test","writeOnly":true}`},
		}},
		{"blueprint", `{}`, "bp1", []exchange{
			{method: "POST", url: "/blueprints/search", response: `{"edges":[],"pageInfo":{"hasNextPage":true,"endCursor":"next"}}`},
			{method: "POST", url: "/blueprints/search", response: `{"edges":[{"node":{"id":"bp1"}}]}`, check: func(data map[string]any) {
				if data["after"] != "next" {
					t.Error("missing search cursor")
				}
			}},
			{method: "GET", url: "/blueprints/bp1", response: `{"id":"bp1"}`},
		}},
		{"role_attachment", `{"flows_project_id":"project"}`, "bind1", []exchange{
			{method: "GET", url: "/flows-projects", response: `[{"id":"other","roleBindings":[{"id":"skip"}]},{"id":"project","roleBindings":[{"id":"bind1"}]}]`},
			{method: "GET", url: "/flows-project-role-bindings/bind1", response: `{"id":"bind1","flowsProjectID":"project"}`},
		}},
		{"named_webhook_secret_header", `{"webhook_id":"hook"}`, "hook/Key", []exchange{
			{method: "GET", url: "/named-webhooks-integrations/hook", response: `{"id":"hook","secretHeaders":["Key"]}`},
			{method: "GET", url: "/named-webhooks-integrations/hook", response: `{"id":"hook","secretHeaders":["Key"]}`},
		}},
		{"version", `{"module_id":"mod"}`, "v1", []exchange{
			{method: "GET", url: "/modules/mod/versions", response: `{"items":[{"id":"v1"}]}`},
			{method: "GET", url: "/modules/mod/version?id=v1", response: `{"id":"v1","number":"1.2.0"}`},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			client := fixture(t, tt.requests...)
			name := "infraweave_" + tt.name
			managed := configuredResource(t, ctx, name, client)
			var identity resource.IdentitySchemaResponse
			managed.(resource.ResourceWithIdentity).IdentitySchema(
				ctx,
				resource.IdentitySchemaRequest{},
				&identity,
			)
			p := NewInfraweaveProvider("test")().(provider.ProviderWithListResources)
			for _, factory := range p.ListResources(ctx) {
				l := factory()
				var meta resource.MetadataResponse
				l.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
				if meta.TypeName != name {
					continue
				}
				var schema list.ListResourceSchemaResponse
				l.ListResourceConfigSchema(ctx, list.ListResourceSchemaRequest{}, &schema)
				raw, err := tf.ValueFromJSON(
					[]byte(tt.config),
					schema.Schema.Type().TerraformType(ctx),
				)
				if err != nil {
					t.Fatal(err)
				}
				l.(list.ListResourceWithConfigure).Configure(
					ctx,
					resource.ConfigureRequest{ProviderData: client},
					&resource.ConfigureResponse{},
				)
				var stream list.ListResultsStream
				l.List(
					ctx,
					list.ListRequest{
						Config:                 tfsdk.Config{Schema: schema.Schema, Raw: raw},
						IncludeResource:        true,
						Limit:                  1,
						ResourceSchema:         resourceSchemas[name](),
						ResourceIdentitySchema: identity.IdentitySchema,
					},
					&stream,
				)
				count := 0
				for result := range stream.Results {
					if result.Diagnostics.HasError() {
						t.Fatal(result.Diagnostics)
					}
					for _, v := range []tf.Value{result.Identity.Raw, result.Resource.Raw} {
						if !field(t, v, "id").Equal(tf.NewValue(tf.String, tt.id)) {
							t.Fatalf("expected %q, found %v", tt.id, v)
						}
					}
					count++
				}
				if count != 1 {
					t.Fatalf("got %d matches", count)
				}
				return
			}
			t.Fatal("missing list registration")
		})
	}
}
