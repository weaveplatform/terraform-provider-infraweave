package provider

import (
	"context"
	"io"
	"maps"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/crud"
)

// catalogReader returns minimal successful responses for schema and state mapping tests.
type catalogReader struct {
	kind  string
	calls int
}

func (r *catalogReader) Do(req *http.Request) (*http.Response, error) {
	r.calls++
	body := `{"id":"test"}`
	switch r.kind {
	case "binding":
		body = `{"id":"role","user":{"id":"user"}}`
	case "dependency":
		body = `{"id":"dep","references":[{"id":"ref","inputName":"region"}]}`
	case "empty-list":
		body = `{"items":[]}`
		switch req.URL.Path {
		case "/api/v1/security-email",
			"/api/v1/default-private-worker-pool-runner-image",
			"/api/v1/audit-trail/webhook":
			body = "null"
		}
	case "denied-list":
		return &http.Response{
			Request:    req,
			StatusCode: 403,
			Body:       io.NopCloser(strings.NewReader(`{"status":403}`)),
		}, nil
	case "default_runner_image", "account", "security_email", "gitlab_webhook_endpoint":
		body = `"test"`
	case "ips", "tool_versions":
		body = `["1.2.3.4"]`
	case "spaces",
		"contexts",
		"stacks",
		"modules",
		"repos",
		"policies",
		"ai_integrations",
		"azure_integrations",
		"aws_integrations",
		"worker_pools",
		"vcs_agent_pools",
		"role_actions",
		"saved_filters":
		body = `{"items":[]}`
	case "space_by_path":
		body = `{"items":[{"id":"test","name":"Platform"}]}`
	case "stack_dependency_reference":
		body = `{"items":[{"dependsOn":[{"id":"test","references":[{"id":"test","inputName":"region"}]}]}]}`
	case "context_attachment", "aws_integration_attachment", "azure_integration_attachment":
		body = `{"attachedStacks":[{"id":"test","stackId":"test"}]}`
	case "drift_detection",
		"aws_role",
		"stack_aws_role",
		"gcp_service_account",
		"stack_gcp_service_account",
		"webhook":
		body = `{"id":"test","integrations":{"aws":{"activated":true},"gcp":{"activated":true},"driftDetection":{"activated":true},"webhooks":[{"id":"test"}]}}`
	case "space":
		body = `{"id":"test","name":"Platform","parentSpace":"test","labels":[],"inheritEntities":true}`
	}
	if req.Method != http.MethodGet && r.kind != "space" && r.kind != "empty-list" {
		body = `{"id":"test"}`
	}
	if r.kind == "fail-refresh" && req.Method == http.MethodGet {
		return (&catalogReader{kind: "denied-list"}).Do(req)
	}
	status := http.StatusOK
	if req.Method == http.MethodPost {
		status = http.StatusCreated
	}
	return &http.Response{
		Request:    req,
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func catalogClient(t *testing.T, name string) *sdk.Client {
	t.Helper()
	tr := &catalogReader{kind: strings.TrimPrefix(name, "infraweave_")}
	c, e := sdk.New("https://test.invalid", sdk.WithToken("fixture"), sdk.WithHTTPClient(tr))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if tr.calls == 0 {
			t.Error("read made no REST request")
		}
	})
	return c
}

func TestCatalogReads(t *testing.T) {
	ctx := t.Context()
	t.Setenv("TF_VAR_infraweave_stack_id", "test")
	t.Setenv("TF_VAR_infraweave_space_id", "test")
	for name, schema := range datasourceSchemas {
		t.Run("data/"+name, func(t *testing.T) {
			c := catalogClient(t, name)
			s := schema()
			raw := readInputs(t, s.Type().TerraformType(ctx))
			if name == "infraweave_space_by_path" {
				var values map[string]tf.Value
				if err := raw.As(&values); err != nil {
					t.Fatal(err)
				}
				values["space_path"] = tf.NewValue(tf.String, "Platform")
				raw = tf.NewValue(raw.Type(), values)
			}
			for _, f := range NewInfraweaveProvider("test")().DataSources(ctx) {
				ds := f()
				var meta datasource.MetadataResponse
				ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
				if meta.TypeName != name {
					continue
				}
				ds.(datasource.DataSourceWithConfigure).Configure(
					ctx,
					datasource.ConfigureRequest{ProviderData: c},
					&datasource.ConfigureResponse{},
				)
				var invalid datasource.ReadResponse
				ds.Read(
					ctx,
					datasource.ReadRequest{
						Config: tfsdk.Config{
							Schema: s,
							Raw:    tf.NewValue(raw.Type(), tf.UnknownValue),
						},
					},
					&invalid,
				)
				if !invalid.Diagnostics.HasError() {
					t.Fatal("accepted an unknown configuration")
				}
				response := datasource.ReadResponse{State: tfsdk.State{Schema: s}}
				ds.Read(
					ctx,
					datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: raw}},
					&response,
				)
				if response.Diagnostics.HasError() || response.State.Raw.IsNull() {
					t.Fatalf("read failed: %v", response.Diagnostics)
				}
				if id := field(t, response.State.Raw, "id"); id.IsNull() || !id.IsKnown() {
					t.Error("missing data source identity")
				}
				return
			}
			t.Fatal("missing registration")
		})
	}
	for name, schema := range resourceSchemas {
		t.Run("resource/"+name, func(t *testing.T) {
			r := configuredResource(t, ctx, name, catalogClient(t, name))
			s := schema()
			raw := readInputs(t, s.Type().TerraformType(ctx))
			if name == "infraweave_stack_dependency_reference" {
				var values map[string]tf.Value
				if err := raw.As(&values); err != nil {
					t.Fatal(err)
				}
				values["input_name"] = tf.NewValue(tf.String, "region")
				raw = tf.NewValue(raw.Type(), values)
			}
			state := tfsdk.State{Schema: s, Raw: raw}
			response := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &response)
			if response.Diagnostics.HasError() || response.State.Raw.IsNull() {
				t.Fatalf("read failed: %v", response.Diagnostics)
			}
			if !field(t, response.State.Raw, "id").Equal(field(t, raw, "id")) {
				t.Error("refresh changed resource identity")
			}
		})
	}
}

// TestCatalogWrites checks that a successful write survives the subsequent
// refresh, replacement-only resources reject updates, and deletion clears state.
func TestCatalogWrites(t *testing.T) {
	for name, schema := range resourceSchemas {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := t.Context()
				r := configuredResource(t, ctx, name, catalogClient(t, name))
				s := schema()
				raw := readInputs(t, s.Type().TerraformType(ctx))
				var values map[string]tf.Value
				if err := raw.As(&values); err != nil {
					t.Fatal(err)
				}
				values = maps.Clone(values)
				values["id"] = tf.NewValue(tf.String, tf.UnknownValue)
				switch name {
				case "infraweave_space":
					values["name"] = tf.NewValue(tf.String, "Platform")
				case "infraweave_stack_dependency_reference":
					values["input_name"] = tf.NewValue(tf.String, "region")
				case "infraweave_stack_destructor":
					values["deactivated"] = tf.NewValue(tf.Bool, true)
				}
				plan := tfsdk.Plan{Schema: s, Raw: tf.NewValue(raw.Type(), values)}
				prior := maps.Clone(values)
				prior["id"] = tf.NewValue(tf.String, "test")
				checkSchemaMismatch(
					t,
					r,
					plan,
					tfsdk.State{Schema: s, Raw: tf.NewValue(raw.Type(), prior)},
				)
				created := resource.CreateResponse{State: tfsdk.State{Schema: s}}
				r.Create(ctx, resource.CreateRequest{Plan: plan}, &created)
				if created.Diagnostics.HasError() {
					t.Fatalf("create: %v", created.Diagnostics)
				}
				id := field(t, created.State.Raw, "id")
				if id.IsNull() || !id.IsKnown() {
					t.Fatal("missing identity")
				}
				plan.Raw = created.State.Raw
				updated := resource.UpdateResponse{State: created.State}
				r.Update(ctx, resource.UpdateRequest{Plan: plan, State: created.State}, &updated)
				switch name {
				case "infraweave_azure_integration_consent",
					"infraweave_plugin",
					"infraweave_plugin_template",
					"infraweave_policy_attachment",
					"infraweave_role_attachment",
					"infraweave_run",
					"infraweave_task",
					"infraweave_version",
					"infraweave_worker_pool_recycle":
					if !updated.Diagnostics.HasError() ||
						updated.Diagnostics.Errors()[0].Summary() != "Replacement required" {
						t.Fatalf("expected replacement: %v", updated.Diagnostics)
					}
				default:
					if updated.Diagnostics.HasError() {
						t.Fatalf("update: %v", updated.Diagnostics)
					}
					if !field(t, updated.State.Raw, "id").Equal(id) {
						t.Fatal("update changed identity")
					}
				}
				// A denied post-write read must leave the successful write identity in state.
				failed := configuredResource(t, ctx, name, catalogClient(t, "fail-refresh"))
				partial := resource.CreateResponse{State: tfsdk.State{Schema: s}}
				failed.Create(
					ctx,
					resource.CreateRequest{
						Plan: tfsdk.Plan{Schema: s, Raw: tf.NewValue(raw.Type(), values)},
					},
					&partial,
				)
				if !partial.Diagnostics.HasError() || partial.State.Raw.IsNull() ||
					!field(t, partial.State.Raw, "id").Equal(id) {
					t.Fatalf("create lost identity after a denied refresh: %v", partial.Diagnostics)
				}
				partialUpdate := resource.UpdateResponse{State: created.State}
				failed.Update(
					ctx,
					resource.UpdateRequest{Plan: plan, State: created.State},
					&partialUpdate,
				)
				if !partialUpdate.Diagnostics.HasError() ||
					!field(t, partialUpdate.State.Raw, "id").Equal(id) {
					t.Fatal("update lost identity after a denied refresh")
				}
				deleted := resource.DeleteResponse{State: updated.State}
				r.Delete(ctx, resource.DeleteRequest{State: updated.State}, &deleted)
				if deleted.Diagnostics.HasError() || !deleted.State.Raw.IsNull() {
					t.Fatalf("delete: %v", deleted.Diagnostics)
				}
			})
		})
	}
}

// TestCatalogDiscovery distinguishes an empty listing from a denied request for every resource.
func TestCatalogDiscovery(t *testing.T) {
	ctx := t.Context()
	p := NewInfraweaveProvider("test")().(provider.ProviderWithListResources)
	for _, factory := range p.ListResources(ctx) {
		l := factory()
		var meta resource.MetadataResponse
		l.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		t.Run(meta.TypeName, func(t *testing.T) {
			var schema list.ListResourceSchemaResponse
			l.ListResourceConfigSchema(ctx, list.ListResourceSchemaRequest{}, &schema)
			typ := schema.Schema.Type().TerraformType(ctx)
			attrs := typ.(tf.Object).AttributeTypes
			values := map[string]tf.Value{}
			for k := range attrs {
				values[k] = tf.NewValue(tf.String, nil)
			}
			for _, k := range []string{"stack_id", "integration_id", "webhook_id", "template_id", "module_id", "repo_id", "context_id"} {
				if _, ok := attrs[k]; ok {
					values[k] = tf.NewValue(tf.String, "test")
					break
				}
			}
			for _, tc := range []struct {
				mode      string
				wantError bool
			}{{"empty-list", false}, {"denied-list", true}} {
				client := catalogClient(t, tc.mode)
				l.(list.ListResourceWithConfigure).Configure(
					ctx,
					resource.ConfigureRequest{ProviderData: client},
					&resource.ConfigureResponse{},
				)
				var invalid list.ListResultsStream
				l.List(
					ctx,
					list.ListRequest{
						Config: tfsdk.Config{
							Schema: schema.Schema,
							Raw:    tf.NewValue(typ, tf.UnknownValue),
						},
					},
					&invalid,
				)
				failed := false
				for item := range invalid.Results {
					failed = item.Diagnostics.HasError()
				}
				if !failed {
					t.Fatal("accepted unknown list configuration")
				}
				var stream list.ListResultsStream
				l.List(
					ctx,
					list.ListRequest{
						Config: tfsdk.Config{Schema: schema.Schema, Raw: tf.NewValue(typ, values)},
						Limit:  1,
					},
					&stream,
				)
				count := 0
				for result := range stream.Results {
					if !result.Diagnostics.HasError() {
						t.Fatalf("unexpected result from %s", tc.mode)
					}
					count++
				}
				if count > 1 || (count == 1) != tc.wantError {
					t.Errorf("%s returned %d errors", tc.mode, count)
				}
			}
		})
	}
}

// TestCatalogImport checks that query identities can seed a refresh without any REST calls.
func TestCatalogImport(t *testing.T) {
	ctx := t.Context()
	for name, schema := range resourceSchemas {
		t.Run(name, func(t *testing.T) {
			client, err := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(&deny{t: t}),
			)
			if err != nil {
				t.Fatal(err)
			}
			r := configuredResource(t, ctx, name, client)
			var idSchema resource.IdentitySchemaResponse
			r.(resource.ResourceWithIdentity).IdentitySchema(
				ctx,
				resource.IdentitySchemaRequest{},
				&idSchema,
			)
			identity := &tfsdk.ResourceIdentity{
				Schema: idSchema.IdentitySchema,
				Raw:    tf.NewValue(idSchema.IdentitySchema.Type().TerraformType(ctx), nil),
			}
			fields := map[string]any{}
			for k := range identity.Schema.GetAttributes() {
				switch k {
				case "module_id",
					"context_id",
					"user_id",
					"api_key_id",
					"idp_group_mapping_id",
					"flows_project_id":
					continue
				}
				fields[k] = "test"
			}
			if name == "infraweave_context_attachment" {
				fields["context_id"] = "ctx"
			}
			if name == "infraweave_version" {
				fields["module_id"] = "module"
			}
			if d := crud.SetIdentity(ctx, identity, fields); d.HasError() {
				t.Fatal(d)
			}
			s := schema()
			state := tfsdk.State{Schema: s, Raw: tf.NewValue(s.Type().TerraformType(ctx), nil)}
			resp := resource.ImportStateResponse{State: state, Identity: identity}
			r.(resource.ResourceWithImportState).ImportState(
				ctx,
				resource.ImportStateRequest{Identity: identity},
				&resp,
			)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			for k, v := range fields {
				if !field(t, resp.State.Raw, k).Equal(tf.NewValue(tf.String, v)) {
					t.Errorf("import lost %s", k)
				}
			}
			if planner, ok := r.(resource.ResourceWithModifyPlan); ok {
				plan := tfsdk.Plan{Raw: resp.State.Raw, Schema: s}
				var result resource.ModifyPlanResponse
				planner.ModifyPlan(
					ctx,
					resource.ModifyPlanRequest{State: resp.State, Plan: plan},
					&result,
				)
				if result.Diagnostics.HasError() || len(result.RequiresReplace) > 0 {
					t.Fatal("identical plan requires replacement", result.Diagnostics)
				}
			}
		})
	}
}

// TestCatalogInterrupted ensures a canceled operation never starts a REST call
// and a failed plan/state decode never mutates existing infrastructure.
func TestCatalogInterrupted(t *testing.T) {
	for name, schema := range resourceSchemas {
		t.Run(name, func(t *testing.T) {
			tr := &deny{t: t}
			client, err := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(tr),
			)
			if err != nil {
				t.Fatal(err)
			}
			r := configuredResource(t, t.Context(), name, client)
			s := schema()
			typ := s.Type().TerraformType(t.Context())
			raw := readInputs(t, typ)
			for _, canceled := range []bool{true, false} {
				ctx, cancel := context.WithCancel(t.Context())
				val := raw
				if canceled {
					cancel()
				} else {
					val = tf.NewValue(typ, tf.UnknownValue)
				}
				state := tfsdk.State{Schema: s, Raw: val}
				plan := tfsdk.Plan{Schema: s, Raw: val}
				var created resource.CreateResponse
				r.Create(ctx, resource.CreateRequest{Plan: plan}, &created)
				updated := resource.UpdateResponse{State: state}
				r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &updated)
				read := resource.ReadResponse{State: state}
				r.Read(ctx, resource.ReadRequest{State: state}, &read)
				deleted := resource.DeleteResponse{State: state}
				r.Delete(ctx, resource.DeleteRequest{State: state}, &deleted)
				cancel()
				if !created.Diagnostics.HasError() || !updated.Diagnostics.HasError() ||
					!read.Diagnostics.HasError() ||
					!deleted.Diagnostics.HasError() {
					t.Fatalf("expected diagnostics for canceled=%t", canceled)
				}
				if !updated.State.Raw.Equal(val) || !read.State.Raw.Equal(val) ||
					!deleted.State.Raw.Equal(val) {
					t.Fatal("interrupted operation modified state")
				}
			}
			// A corrupt plan must also be rejected when the prior state is valid.
			var update resource.UpdateResponse
			r.Update(
				t.Context(),
				resource.UpdateRequest{
					State: tfsdk.State{Schema: s, Raw: raw},
					Plan:  tfsdk.Plan{Schema: s, Raw: tf.NewValue(typ, tf.UnknownValue)},
				},
				&update,
			)
			if !update.Diagnostics.HasError() {
				t.Fatal("accepted unknown update plan")
			}
			if tr.calls != 0 {
				t.Fatalf("unexpected requests: %d", tr.calls)
			}
		})
	}
}

// checkNilMapping verifies that an absent response cannot erase an existing ID.
func checkNilMapping[T any](
	t *testing.T,
	name string,
	mapper func(context.Context, T, map[string]any, *diag.Diagnostics) T,
) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		var before T
		model := reflect.ValueOf(&before).Elem()
		id := model.FieldByName("ID")
		if !id.IsValid() {
			id = model.FieldByName("Id")
		}
		id.Set(reflect.ValueOf(types.StringValue("prior")))
		var d diag.Diagnostics
		after := mapper(t.Context(), before, nil, &d)
		if d.HasError() || !reflect.DeepEqual(before, after) {
			t.Fatal("nil response modified state", d)
		}
	})
}

func TestLegacyImports(t *testing.T) {
	ctx := t.Context()
	for name, schema := range resourceSchemas {
		t.Run(name, func(t *testing.T) {
			kind := strings.TrimPrefix(name, "infraweave_")
			c, err := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(&deny{t: t}),
			)
			if err != nil {
				t.Fatal(err)
			}
			id, want := "test", "test"
			switch kind {
			case "task":
				id = "stack/test"
			case "template_version":
				want = "01JDE8Z7WJ70X2CNSW37Y8FPRE"
				id = "template-" + want
			case "role_attachment":
				id = "USER/role"
				want = "role"
				c = catalogClient(t, "binding")
			case "stack_dependency_reference":
				id = "app/net/region"
				want = "ref"
				c = catalogClient(t, "dependency")
			case "environment_variable", "mounted_file":
				id = "stack/app/region"
				want = id
			case "webhook":
				id = "stack/app/test"
			case "drift_detection",
				"aws_role",
				"stack_aws_role",
				"gcp_service_account",
				"stack_gcp_service_account":
				id = "stack/app"
				want = id
			case "template_deployment":
				id = "template/test"
			case "scheduled_run",
				"scheduled_task",
				"scheduled_delete_stack",
				"context_attachment",
				"policy_attachment",
				"aws_integration_attachment",
				"azure_integration_attachment",
				"stack_dependency":
				id = "parent/test"
				want = id
			}
			r := configuredResource(t, ctx, name, c).(resource.ResourceWithImportState)
			s := schema()
			run := func(value string) resource.ImportStateResponse {
				out := resource.ImportStateResponse{
					State: tfsdk.State{
						Schema: s,
						Raw:    tf.NewValue(s.Type().TerraformType(ctx), nil),
					},
				}
				r.ImportState(ctx, resource.ImportStateRequest{ID: value}, &out)
				return out
			}
			if kind != "space" && !run("").Diagnostics.HasError() {
				t.Error("accepted empty import")
			}
			result := run(id)
			if kind == "run" || kind == "version" {
				if !result.Diagnostics.HasError() {
					t.Error("accepted unsupported string import")
				}
				return
			}
			if result.Diagnostics.HasError() ||
				!field(t, result.State.Raw, "id").Equal(tf.NewValue(tf.String, want)) {
				t.Fatalf("import %q failed: %v", id, result.Diagnostics)
			}
		})
	}
}

func TestRootSpaceResolution(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct {
		name      string
		requests  []exchange
		wantError bool
	}{
		{"paginated", []exchange{
			{method: "GET", url: "/spaces", response: `{"items":[{"id":"child","parentSpace":"top"}],"nextCursor":"next"}`},
			{method: "GET", url: "/spaces?cursor=next", response: `{"items":[{"id":"top"}]}`},
			{method: "GET", url: "/spaces/top", response: `{"id":"top","name":"Root"}`},
		}, false},
		{"absent", []exchange{{method: "GET", url: "/spaces", response: `{"items":[]}`}}, true},
		{"invalid", []exchange{{method: "GET", url: "/spaces", response: `{"items":[{"id":"top"}]}`}, {method: "GET", url: "/spaces/top", response: `{}`}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := fixture(t, tc.requests...)
			for _, factory := range NewInfraweaveProvider("test")().DataSources(ctx) {
				ds := factory()
				var meta datasource.MetadataResponse
				ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
				if meta.TypeName != "infraweave_space" {
					continue
				}
				ds.(datasource.DataSourceWithConfigure).Configure(
					ctx,
					datasource.ConfigureRequest{ProviderData: c},
					&datasource.ConfigureResponse{},
				)
				schema := datasourceSchemas[meta.TypeName]()
				raw, err := (tfprotov6.DynamicValue{JSON: []byte(`{"space_id":"root"}`)}).Unmarshal(
					schema.Type().TerraformType(ctx),
				)
				if err != nil {
					t.Fatal(err)
				}
				resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
				ds.Read(
					ctx,
					datasource.ReadRequest{Config: tfsdk.Config{Raw: raw, Schema: schema}},
					&resp,
				)
				if resp.Diagnostics.HasError() != tc.wantError {
					t.Fatal(resp.Diagnostics)
				}
				if !tc.wantError &&
					!field(t, resp.State.Raw, "id").Equal(tf.NewValue(tf.String, "top")) {
					t.Fatal("incorrect root")
				}
				return
			}
			t.Fatal("missing space registration")
		})
	}
}

// checkSchemaMismatch verifies that the provider surfaces Framework diagnostics
// when Terraform supplies an incompatible state or identity schema.
func checkSchemaMismatch(t *testing.T, r resource.Resource, plan tfsdk.Plan, state tfsdk.State) {
	t.Helper()
	ctx := t.Context()
	legacy := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"legacy_id": schema.StringAttribute{Computed: true},
		},
	}
	mismatch := identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"tenant": identityschema.StringAttribute{RequiredForImport: true},
		},
	}
	for _, target := range []string{"state", "identity"} {
		fresh := func() (tfsdk.State, *tfsdk.ResourceIdentity) {
			if target == "state" {
				return tfsdk.State{
					Schema: legacy,
					Raw:    tf.NewValue(legacy.Type().TerraformType(ctx), nil),
				}, nil
			}
			return tfsdk.State{
				Schema: state.Schema,
			}, &tfsdk.ResourceIdentity{
				Schema: mismatch,
				Raw:    tf.NewValue(mismatch.Type().TerraformType(ctx), nil),
			}
		}
		var create resource.CreateResponse
		create.State, create.Identity = fresh()
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &create)
		if !create.Diagnostics.HasError() {
			t.Error("create accepted incompatible schema")
		}
		var update resource.UpdateResponse
		update.State, update.Identity = fresh()
		r.Update(ctx, resource.UpdateRequest{State: state, Plan: plan}, &update)
		if !update.Diagnostics.HasError() {
			t.Error("update accepted incompatible schema")
		}
		var read resource.ReadResponse
		read.State, read.Identity = fresh()
		r.Read(ctx, resource.ReadRequest{State: state}, &read)
		if !read.Diagnostics.HasError() {
			t.Error("read accepted incompatible schema")
		}
	}
}

func TestSpaceParentFailures(t *testing.T) {
	ctx := t.Context()
	s := resourceSchemas["infraweave_space"]()
	raw, err := (tfprotov6.DynamicValue{JSON: []byte(`{"name":"child","parent_space_id":"root"}`)}).Unmarshal(
		s.Type().TerraformType(ctx),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, req := range []exchange{
		{method: "GET", url: "/spaces", response: "invalid"},
		{method: "GET", url: "/spaces", status: 403, response: `{"status":403}`},
		{method: "GET", url: "/spaces", status: 204},
	} {
		r := configuredResource(t, ctx, "infraweave_space", fixture(t, req))
		out := resource.CreateResponse{State: tfsdk.State{Schema: s}}
		r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: raw}}, &out)
		if !out.Diagnostics.HasError() {
			t.Fatal("created space without a parent")
		}
	}
}
