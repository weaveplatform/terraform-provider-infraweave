package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"

	"github.com/weaveplatform/infraweave/pkg/sdk"
)

func TestRegisteredSchemas(t *testing.T) {
	server := providerserver.NewProtocol6(NewInfraweaveProvider("test")())()
	response, err := server.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range response.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Errorf("%s: %s", d.Summary, d.Detail)
		}
	}
	identities, err := server.GetResourceIdentitySchemas(
		t.Context(),
		&tfprotov6.GetResourceIdentitySchemasRequest{},
	)
	if err != nil || len(identities.Diagnostics) > 0 {
		t.Fatalf("identity schema error: %v %v", err, identities)
	}
	if len(response.ListResourceSchemas) != len(resourceSchemas) {
		t.Fatalf("got %d list schemas", len(response.ListResourceSchemas))
	}
	for name := range resourceSchemas {
		if response.ListResourceSchemas[name] == nil || identities.IdentitySchemas[name] == nil {
			t.Errorf("missing list or identity schema for %s", name)
		}
		if response.ResourceSchemas[name] == nil {
			t.Errorf("missing resource %s", name)
		}
	}
	for name := range datasourceSchemas {
		if response.DataSourceSchemas[name] == nil {
			t.Errorf("missing data source %s", name)
		}
	}
}

type exchange struct {
	method, url, response string
	status                int
	check                 func(map[string]any)
}
type transport struct {
	t        *testing.T
	requests []exchange
}

func (s *transport) Do(req *http.Request) (*http.Response, error) {
	t := s.t
	t.Helper()
	if len(s.requests) == 0 {
		t.Fatalf("unexpected %s %s", req.Method, req.URL)
	}
	expected := s.requests[0]
	s.requests = s.requests[1:]
	if req.Method != expected.method || req.URL.RequestURI() != "/api/v1"+expected.url {
		t.Fatalf("got %s %s, want %s %s", req.Method, req.URL, expected.method, expected.url)
	}
	if req.Header.Get("Authorization") != "Bearer fixture" {
		t.Fatal("missing bearer token")
	}
	if expected.check != nil {
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		expected.check(body)
	}
	status := expected.status
	if status == 0 {
		status = 200
	}
	content := "application/json"
	if status >= 400 {
		content = "application/problem+json"
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{content}},
		Body:       io.NopCloser(strings.NewReader(expected.response)),
		Request:    req,
	}, nil
}

func fixture(t *testing.T, requests ...exchange) *sdk.Client {
	s := &transport{t, requests}
	t.Cleanup(func() {
		if len(s.requests) != 0 {
			t.Errorf("missed %d REST requests", len(s.requests))
		}
	})
	c, e := sdk.New("https://test.invalid", sdk.WithToken("fixture"), sdk.WithHTTPClient(s))
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func source(t *testing.T, name string, client *sdk.Client, config string) tf.Value {
	ctx := t.Context()
	for _, factory := range NewInfraweaveProvider("test")().DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		if meta.TypeName != "infraweave_"+name {
			continue
		}
		ds.(datasource.DataSourceWithConfigure).Configure(
			ctx,
			datasource.ConfigureRequest{ProviderData: client},
			&datasource.ConfigureResponse{},
		)
		sch := datasourceSchemas[meta.TypeName]()
		raw, e := tf.ValueFromJSON([]byte(config), sch.Type().TerraformType(ctx))
		if e != nil {
			t.Fatal(e)
		}
		response := datasource.ReadResponse{State: tfsdk.State{Schema: sch, Raw: raw}}
		ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Raw: raw, Schema: sch}}, &response)
		if response.Diagnostics.HasError() {
			t.Fatal(response.Diagnostics)
		}
		return response.State.Raw
	}
	t.Fatal(name)
	return tf.Value{}
}

func field(t *testing.T, v tf.Value, name string) tf.Value {
	t.Helper()
	var fields map[string]tf.Value
	if e := v.As(&fields); e != nil {
		t.Fatal(e)
	}
	value, ok := fields[name]
	if !ok {
		t.Fatal(name)
	}
	return value
}

func TestCollections(t *testing.T) {
	client := fixture(
		t,
		exchange{
			method:   "GET",
			url:      "/contexts",
			response: `{"items":[{"id":"a"}],"nextCursor":"one two"}`,
		},
		exchange{
			method:   "GET",
			url:      "/contexts?cursor=one+two",
			response: `{"items":[{"id":"b","space":"tenant"}]}`,
		},
	)
	state := source(t, "contexts", client, "{}")
	var items []tf.Value
	if e := field(t, state, "contexts").As(&items); e != nil || len(items) != 2 {
		t.Fatal(e, items)
	}
	if !field(t, items[1], "context_id").Equal(tf.NewValue(tf.String, "b")) {
		t.Fatal(items)
	}
}

func TestNestedSource(t *testing.T) {
	client := fixture(
		t,
		exchange{
			method:   "GET",
			url:      "/stacks/project/scheduled-run?id=nightly",
			response: `{"id":"nightly","name":"Nightly"}`,
		},
	)
	state := source(t, "scheduled_run", client, `{"scheduled_run_id":"project/nightly"}`)
	if !field(t, state, "stack_id").Equal(tf.NewValue(tf.String, "project")) {
		t.Fatal(state)
	}
}

func TestRoleLifecycle(t *testing.T) {
	var output bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &output)
	client := fixture(
		t,
		exchange{
			method:   "POST",
			url:      "/roles",
			status:   201,
			response: `{"id":"role1","slug":"stale"}`,
			check: func(body map[string]any) {
				if body["name"] != "Reader" || len(body["actions"].([]any)) != 1 {
					t.Fatal(body)
				}
			},
		},
		exchange{
			method:   "GET",
			url:      "/roles/role1",
			status:   404,
			response: `{"type":"urn:infraweave:problem:not-found","status":404,"title":"Not Found"}`,
		},
		exchange{
			method:   "GET",
			url:      "/roles/role1",
			response: `{"id":"role1","name":"Reader","slug":"reader"}`,
		},
		exchange{method: "GET", url: "/roles/role1", response: `{"id":"role1","name":"Drift"}`},
		exchange{
			method:   "PUT",
			url:      "/roles/role1",
			response: `{"id":"role1","name":"Reader","slug":"reader"}`,
		},
		exchange{method: "GET", url: "/roles/role1", response: `{"id":"role1","name":"Drift"}`},
		exchange{
			method:   "GET",
			url:      "/roles/role1",
			response: `{"id":"role1","name":"Reader","slug":"reader"}`,
		},
		exchange{method: "GET", url: "/roles/role1", status: 404, response: `{}`},
		exchange{method: "DELETE", url: "/roles/role1", response: `{"id":"role1"}`},
	)
	r := configuredResource(t, ctx, "infraweave_role", client)
	sch := resourceSchemas["infraweave_role"]()
	raw, e := tf.ValueFromJSON(
		[]byte(`{"name":"Reader","actions":["STACK_READ"]}`),
		sch.Type().TerraformType(ctx),
	)
	if e != nil {
		t.Fatal(e)
	}
	plan := tfsdk.Plan{Schema: sch, Raw: raw}
	create := resource.CreateResponse{State: tfsdk.State{Schema: sch}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &create)
	if create.Diagnostics.HasError() {
		t.Fatal(create.Diagnostics)
	}
	if !field(t, create.State.Raw, "slug").Equal(tf.NewValue(tf.String, "reader")) {
		t.Fatal("expected slug from GET")
	}
	read := resource.ReadResponse{State: create.State}
	r.Read(ctx, resource.ReadRequest{State: create.State}, &read)
	if read.Diagnostics.HasError() ||
		!field(t, read.State.Raw, "name").Equal(tf.NewValue(tf.String, "Drift")) {
		t.Fatal(read.Diagnostics, read.State.Raw)
	}
	update := resource.UpdateResponse{State: read.State}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: read.State}, &update)
	if update.Diagnostics.HasError() {
		t.Fatal(update.Diagnostics)
	}
	read = resource.ReadResponse{State: update.State}
	r.Read(ctx, resource.ReadRequest{State: update.State}, &read)
	if !read.Diagnostics.HasError() || read.State.Raw.IsNull() {
		t.Fatal("untyped 404 must not discard state")
	}
	del := resource.DeleteResponse{State: update.State}
	r.Delete(ctx, resource.DeleteRequest{State: update.State}, &del)
	if !del.State.Raw.IsNull() {
		t.Fatal("deleted role was retained in state")
	}
	if del.Diagnostics.HasError() {
		t.Fatal(del.Diagnostics)
	}
	if strings.Contains(output.String(), "STACK_READ") ||
		strings.Contains(output.String(), "Drift") {
		t.Fatal("request or response value logged")
	}
	events, err := tflogtest.MultilineJSONDecode(&output)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Successfully created infraweave_role with ID: role1": "debug",
		"Finished Create Method: infraweave_role":             "debug",
		"Reading infraweave_role with ID: role1":              "debug",
		"Finished Read Method: infraweave_role":               "debug",
		"Updating infraweave_role with ID: role1":             "debug",
		"Finished updating infraweave_role with ID: role1":    "debug",
		"Deleting infraweave_role with ID: role1":             "info",
		"Deleted infraweave_role with ID: role1":              "debug",
		"Removing infraweave_role from Terraform state":       "debug",
		"Finished Delete Method: infraweave_role":             "debug",
	}
	sequence := []string{
		"Starting creation of resource: infraweave_role",
		"Successfully created infraweave_role with ID: role1",
		"Starting Read method for: infraweave_role",
		"Reading infraweave_role with ID: role1",
		"Finished Read Method: infraweave_role",
		"Finished Create Method: infraweave_role",
		"Updating infraweave_role with ID: role1",
		"Starting Read method for: infraweave_role",
		"Finished Read Method: infraweave_role",
		"Finished updating infraweave_role with ID: role1",
		"Starting deletion of resource: infraweave_role",
		"Deleting infraweave_role with ID: role1",
		"Deleted infraweave_role with ID: role1",
		"Removing infraweave_role from Terraform state",
		"Finished Delete Method: infraweave_role",
	}
	payloads := 0
	initiators := map[string]bool{"Read": true, "Create": true, "Update": true}
	for _, event := range events {
		if len(sequence) > 0 && event["@message"] == sequence[0] {
			sequence = sequence[1:]
		}
		switch event["@message"] {
		case "Final JSON to be sent to Infraweave REST API for resource infraweave_role":
			payload, _ := event["json"].(string)
			if event["@level"] != "debug" || event["operation"] != "Construct" ||
				event["type_name"] != "infraweave_role" ||
				!json.Valid([]byte(payload)) {
				t.Fatal("invalid request debug event")
			}
			payloads++
		case "Finished constructing REST request for resource infraweave_role":
			if payloads == 0 {
				t.Fatal("completion logged before the request")
			}
		}
		if event["@message"] == "Reading infraweave_role with ID: role1" {
			op, _ := event["initiating_operation"].(string)
			delete(initiators, op)
		}
		message, _ := event["@message"].(string)
		if level, ok := want[message]; ok {
			if event["@level"] != level || event["id"] != "role1" ||
				event["type_name"] != "infraweave_role" {
				t.Errorf("wrong lifecycle fields: %v", event)
			}
			delete(want, message)
		}
	}
	if len(sequence) != 0 {
		t.Errorf("missing or out of order events: %v", sequence)
	}
	if payloads != 2 {
		t.Errorf("expected create and update debug payloads, got %d", payloads)
	}
	if len(initiators) > 0 {
		t.Errorf("missing Read initiators: %v", initiators)
	}
	if len(want) > 0 {
		t.Errorf("missing log entries: %v", want)
	}
}

func configuredResource(
	t *testing.T,
	ctx context.Context,
	name string,
	c *sdk.Client,
) resource.Resource {
	for _, f := range NewInfraweaveProvider("test")().Resources(ctx) {
		r := f()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		if meta.TypeName == name {
			r.(resource.ResourceWithConfigure).Configure(
				ctx,
				resource.ConfigureRequest{ProviderData: c},
				&resource.ConfigureResponse{},
			)
			return r
		}
	}
	t.Fatal(name)
	return nil
}

// Denials exercise every registered read path without requiring a provisioned
// tenant. They prove dispatch and error propagation, not server conformance.
type deny struct {
	write bool
	t     *testing.T
	calls int
}

func (d *deny) Do(req *http.Request) (*http.Response, error) {
	d.calls++
	if (req.Method != "GET") != d.write || !strings.HasPrefix(req.URL.Path, "/api/v1/") ||
		strings.ContainsAny(req.URL.Path, "{}") {
		d.t.Errorf("unexpected read: %s %s", req.Method, req.URL)
	}
	return &http.Response{
		StatusCode: 403,
		Header:     http.Header{"Content-Type": []string{"application/problem+json"}},
		Body: io.NopCloser(
			strings.NewReader(
				`{"status":403,"title":"denied","type":"urn:infraweave:problem:forbidden"}`,
			),
		),
		Request: req,
	}, nil
}

func readInputs(t *testing.T, typ tf.Type) tf.Value {
	input := map[string]string{"id": "test"}
	for key, fieldType := range typ.(tf.Object).AttributeTypes {
		if !fieldType.Is(tf.String) {
			continue
		}
		if strings.HasSuffix(key, "_id") || key == "name" || key == "relative_path" ||
			key == "csr" ||
			key == "path" {
			input[key] = "test"
		}
		if strings.HasPrefix(key, "scheduled_") {
			input[key] = "test/job"
		}
		if key == "tool" {
			input[key] = "TERRAFORM_FOSS"
		}
	}
	if _, ok := input["role_id"]; ok {
		delete(input, "stack_id")
		delete(input, "api_key_id")
		delete(input, "idp_group_mapping_id")
		delete(input, "flows_project_id")
	}
	if _, ok := input["stack_id"]; ok {
		delete(input, "module_id")
		if input["context_id"] != "" && (input["name"] != "" || input["relative_path"] != "") {
			delete(input, "context_id")
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := tf.ValueFromJSON(encoded, typ)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assertRESTDenial(t *testing.T, d diag.Diagnostics, operation string) {
	t.Helper()
	if !d.HasError() || d.Errors()[0].Summary() != "Infraweave "+operation+" failed" ||
		!strings.Contains(d.Errors()[0].Detail(), "HTTP 403") {
		t.Errorf("expected a %s permission diagnostic, got %v", operation, d)
	}
}

func TestReadDenials(t *testing.T) {
	ctx := t.Context()
	t.Setenv("TF_VAR_infraweave_stack_id", "test")
	t.Setenv("TF_VAR_infraweave_space_id", "test")
	p := NewInfraweaveProvider("test")()
	for _, f := range p.Resources(ctx) {
		r := f()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		t.Run("resource/"+meta.TypeName, func(t *testing.T) {
			tr := &deny{t: t}
			c, e := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(tr),
			)
			if e != nil {
				t.Fatal(e)
			}
			r.(resource.ResourceWithConfigure).Configure(
				ctx,
				resource.ConfigureRequest{ProviderData: c},
				&resource.ConfigureResponse{},
			)
			s := resourceSchemas[meta.TypeName]()
			state := tfsdk.State{Raw: readInputs(t, s.Type().TerraformType(ctx)), Schema: s}
			var identitySchema resource.IdentitySchemaResponse
			r.(resource.ResourceWithIdentity).IdentitySchema(
				ctx,
				resource.IdentitySchemaRequest{},
				&identitySchema,
			)
			identity := &tfsdk.ResourceIdentity{
				Schema: identitySchema.IdentitySchema,
				Raw:    tf.NewValue(identitySchema.IdentitySchema.Type().TerraformType(ctx), nil),
			}
			response := resource.ReadResponse{State: state, Identity: identity}
			r.Read(ctx, resource.ReadRequest{State: state}, &response)
			if identity.Raw.IsNull() {
				t.Fatalf(
					"Read did not publish identity before the denied request: %v",
					response.Diagnostics,
				)
			}
			for key := range identity.Schema.GetAttributes() {
				if !field(t, identity.Raw, key).Equal(field(t, state.Raw, key)) {
					t.Errorf("identity field %s differs from state", key)
				}
			}
			assertRESTDenial(t, response.Diagnostics, "Read")
			if tr.calls != 1 || !response.Diagnostics.HasError() ||
				!response.State.Raw.Equal(state.Raw) {
				t.Errorf("calls %d, diagnostics %v", tr.calls, response.Diagnostics)
			}
		})
	}
	for _, f := range p.DataSources(ctx) {
		ds := f()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		t.Run("data/"+meta.TypeName, func(t *testing.T) {
			tr := &deny{t: t}
			c, e := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(tr),
			)
			if e != nil {
				t.Fatal(e)
			}
			ds.(datasource.DataSourceWithConfigure).Configure(
				ctx,
				datasource.ConfigureRequest{ProviderData: c},
				&datasource.ConfigureResponse{},
			)
			s := datasourceSchemas[meta.TypeName]()
			q := datasource.ReadRequest{
				Config: tfsdk.Config{Raw: readInputs(t, s.Type().TerraformType(ctx)), Schema: s},
			}
			response := datasource.ReadResponse{State: tfsdk.State{Schema: s}}
			ds.Read(ctx, q, &response)
			if tr.calls != 1 || !response.Diagnostics.HasError() {
				t.Errorf("calls %d, diagnostics %v", tr.calls, response.Diagnostics)
			}
		})
	}
}

func TestWriteDenials(t *testing.T) {
	ctx := t.Context()
	for _, factory := range NewInfraweaveProvider("test")().Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infraweave"}, &meta)
		name := meta.TypeName
		t.Run(name, func(t *testing.T) {
			tr := &deny{t: t, write: true}
			client, e := sdk.New(
				"https://test.invalid",
				sdk.WithToken("fixture"),
				sdk.WithHTTPClient(tr),
			)
			if e != nil {
				t.Fatal(e)
			}
			r.(resource.ResourceWithConfigure).Configure(
				ctx,
				resource.ConfigureRequest{ProviderData: client},
				&resource.ConfigureResponse{},
			)
			s := resourceSchemas[name]()
			raw := readInputs(t, s.Type().TerraformType(ctx))
			state := tfsdk.State{Schema: s, Raw: raw}
			plan := tfsdk.Plan{Schema: s, Raw: raw}
			if name != "infraweave_stack_destructor" {
				resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
				r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
				assertRESTDenial(t, resp.Diagnostics, "Create")
				if !resp.Diagnostics.HasError() || tr.calls != 1 {
					t.Errorf("create calls %d: %v", tr.calls, resp.Diagnostics)
				}
			}
			tr.calls = 0
			switch name {
			case "infraweave_stack_destructor",
				"infraweave_azure_integration_consent",
				"infraweave_plugin",
				"infraweave_plugin_template",
				"infraweave_policy_attachment",
				"infraweave_role_attachment",
				"infraweave_run",
				"infraweave_task",
				"infraweave_version",
				"infraweave_worker_pool_recycle":
			default:
				resp := resource.UpdateResponse{State: state}
				r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
				assertRESTDenial(t, resp.Diagnostics, "Update")
				if !resp.Diagnostics.HasError() || tr.calls != 1 {
					t.Errorf("update calls %d: %v", tr.calls, resp.Diagnostics)
				}
			}
			tr.calls = 0
			switch name {
			case "infraweave_run",
				"infraweave_task",
				"infraweave_stack_activator",
				"infraweave_version",
				"infraweave_worker_pool_recycle":
				return
			}
			resp := resource.DeleteResponse{State: state}
			r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
			assertRESTDenial(t, resp.Diagnostics, "Delete")
			if !resp.Diagnostics.HasError() || tr.calls != 1 {
				t.Errorf("delete calls %d: %v", tr.calls, resp.Diagnostics)
			}
		})
	}
}

func TestAPIKeyPostCreateRead(t *testing.T) {
	for _, status := range []int{200, 403} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			ctx := t.Context()
			client := fixture(
				t,
				exchange{
					method:   "POST",
					url:      "/api-keys",
					status:   201,
					response: `{"id":"key1","secret":"once"}`,
				},
				exchange{
					method:   "GET",
					url:      "/api-keys/key1",
					status:   status,
					response: `{"id":"key1","name":"ci"}`,
				},
				exchange{
					method:   "GET",
					url:      "/api-keys/key1",
					status:   404,
					response: `{"status":404,"title":"Missing","type":"urn:infraweave:problem:not-found"}`,
				},
			)
			r := configuredResource(t, ctx, "infraweave_api_key", client)
			sch := resourceSchemas["infraweave_api_key"]()
			raw, err := tf.ValueFromJSON([]byte(`{"name":"ci"}`), sch.Type().TerraformType(ctx))
			if err != nil {
				t.Fatal(err)
			}
			create := resource.CreateResponse{State: tfsdk.State{Schema: sch}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sch, Raw: raw}}, &create)
			if status == 403 &&
				(!create.Diagnostics.HasError() || !strings.Contains(create.Diagnostics.Errors()[0].Detail(), "API_KEY_READ")) {
				t.Fatal("post-create read must use read permissions", create.Diagnostics)
			}
			if create.Diagnostics.HasError() != (status == 403) {
				t.Fatal(create.Diagnostics)
			}
			if !field(t, create.State.Raw, "id").Equal(tf.NewValue(tf.String, "key1")) ||
				!field(t, create.State.Raw, "secret").Equal(tf.NewValue(tf.String, "once")) {
				t.Fatal("lost identity or one-time secret")
			}
			read := resource.ReadResponse{State: create.State}
			r.Read(ctx, resource.ReadRequest{State: create.State}, &read)
			if read.Diagnostics.HasError() || !read.State.Raw.IsNull() {
				t.Fatal("ordinary refresh should remove a confirmed missing key", read.Diagnostics)
			}
		})
	}
}
