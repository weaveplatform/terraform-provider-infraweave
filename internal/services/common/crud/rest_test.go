package crud

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

type testHTTP func(*http.Request) (*http.Response, error)

func (f testHTTP) Do(q *http.Request) (*http.Response, error) { return f(q) }

func testClient(t *testing.T, status int, body string) Client {
	t.Helper()
	transport := testHTTP(func(q *http.Request) (*http.Response, error) {
		if status == 0 {
			return nil, io.ErrUnexpectedEOF
		}
		return &http.Response{
			Request:    q,
			StatusCode: status,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	c, err := sdk.New(
		"https://test.invalid",
		sdk.WithToken("fixture"),
		sdk.WithHTTPClient(transport),
	)
	if err != nil {
		t.Fatal(err)
	}
	return Client{SDK: c}
}

func TestRouteSelection(t *testing.T) {
	for _, tc := range []struct {
		kind, path string
		fields     object
		want       string
	}{
		{"role_attachment", "/user-role-bindings", object{}, ""},
		{"role_attachment", "/user-role-bindings", object{"user_id": "u", "stack_id": "s"}, ""},
		{"stack_activator", "/stacks/{stackId}/enable", object{"enabled": false, "stack_id": "s"}, "/stacks/s/disable"},
		{"environment_variable", "/stacks/{stackId}/config", object{"name": "A&B", "context_id": "c"}, "/contexts/c/config?id=A%26B"},
		{"mounted_file", "/stacks/{stackId}/config", object{"module_id": "m", "relative_path": "a/b"}, "/modules/m/config?id=a%2Fb"},
		{"mounted_file", "/stacks/{stackId}", object{"stack_id": "s", "context_id": "c"}, ""},
		{"aws_integration", "/aws-integrations/{awsIntegrationId}", object{"name": "a+b"}, "/aws-integration-by-name?name=a%2Bb"},
		{"scheduled_task", "/stacks/{stackId}/task", object{"scheduled_task_id": "s:t"}, "/stacks/s/task?id=t"},
		{"scheduled_task", "/stacks/{stackId}/task", object{"stack_id": "s", "scheduled_task_id": "t"}, "/stacks/s/task?id=t"},
		{"scheduled_task", "/stacks/{stackId}/task", object{}, ""},
		{"stack", "/stacks/{stackId}", object{"id": ".."}, ""},
		{"run", "/stacks/{stackId}", object{"id": "run"}, ""},
	} {
		got, err := route(
			tc.kind,
			Operation{Method: "GET", Path: tc.path, Name: "stackEnable"},
			tc.fields,
		)
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("%s got %q, %v", tc.kind, got, err)
		}
	}
}

func TestRequestProjections(t *testing.T) {
	ctx := t.Context()
	c := testClient(t, 200, `{"items":[{"id":"top"}]}`)
	for _, tc := range []struct {
		kind, key string
		input     object
		want      any
	}{
		{"api_key", "oidcClaimMappings", object{"oidc": []any{object{"claim_mappings": object{"team": "group"}}}}, object{"team": "group"}},
		{"context", "hooks", object{"before_plan": []any{"check"}}, object{"beforePlan": []any{"check"}}},
		{"ai_integration", "provider", object{"openai": []any{object{"api_key": "fixture"}}}, "OPENAI"},
		{"run", "runType", object{"proposed": true}, "PROPOSED"},
		{"stack", "space", object{"space_id": "root"}, "top"},
		{"stack", "namespace", object{"gitlab": []any{object{"namespace": "team"}}}, "team"},
		{"environment_variable", "value", object{"value": "old", "value_wo": "new"}, "new"},
		{"stack", "vendorConfig", object{"terraform_version": "1.8"}, object{"terraform": object{"version": "1.8"}}},
		{"stack", "vendorConfig", object{"opentofu": []any{object{"external_state_access": true, "logging": []any{object{"concise": true}}}}}, object{"opentofu": object{"externalStateAccessEnabled": true, "concise": true}}},
	} {
		got, err := c.construct(ctx, tc.kind, Operation{Fields: tc.key}, tc.input, false)
		if err != nil || !reflect.DeepEqual(obj(got)[tc.key], tc.want) {
			t.Errorf("%s %s got %v %v", tc.kind, tc.key, got, err)
		}
	}
	for _, m := range []object{{"gitlab": object{}, "raw_git": object{}}, {"cloudformation": object{}, "pulumi": object{}}} {
		if _, err := c.construct(
			ctx,
			"stack",
			Operation{Fields: "vendorConfig"},
			m,
			false,
		); err == nil {
			t.Error("conflicting providers accepted")
		}
	}
}

func TestLookupFilters(t *testing.T) {
	root := object{"id": "1", "name": "org"}
	child := object{"id": "2", "name": "dev", "parentSpace": "1"}
	got, err := byPath([]any{child, root}, "/org/dev/")
	if err != nil || got["id"] != "2" {
		t.Fatal(got, err)
	}
	for _, items := range [][]any{{root, root}, {child}, {object{"id": "1", "name": "org", "parentSpace": "1"}}} {
		if _, err := byPath(items, "org"); err == nil {
			t.Error("expected missing, cyclic or ambiguous hierarchy")
		}
	}
	if _, err := one([]any{root, child, root}, "id", "1"); err == nil {
		t.Fatal("accepted duplicate ID")
	}
	rows := []any{
		object{"name": "prod", "labels": []any{"team"}, "workerPool": object{"id": "pool"}},
		object{"name": "test", "lockedAt": "now"},
	}
	for _, query := range []object{
		{"stacks": nil, "locked": object{"equals": false}, "worker_pool": object{"any_of": []any{"pool"}}},
		{"modules": nil, "labels": object{"any_of": []any{"team"}}},
		{"labels": []any{"team"}},
		{"filter_name": "prod"},
	} {
		result := filtered(rows, query)
		if len(result) != 1 || obj(result[0])["name"] != "prod" {
			t.Error(query, result)
		}
	}
}

func TestLookupShapes(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct {
		kind, body string
		fields     object
		ok         bool
	}{
		{"tool_versions", "[]", object{}, false},
		{"role", `[{"id":"r","slug":"admin"}]`, object{"slug": "admin"}, true},
		{"user", `[{"username":"dev"}]`, object{"username": "dev"}, true},
		{"idp_group_mapping", `[{"groupName":"users"}]`, object{"name": "users"}, true},
		{"gitlab_integration", `[{"isDefault":true},{}]`, object{}, true},
		{"azure_devops_integration", "[{}]", object{}, true},
		{"bitbucket_cloud_integration", "[]", object{}, false},
		{"role_actions", `[{"action":"READ"},{"disabled":true}]`, object{}, true},
		{"stack_dependency_reference", "[]", object{}, false},
		{"context_attachment", `{"attachedStacks":[]}`, object{}, false},
		{"template_version", `{"versions":[{"versionNumber":"1"}]}`, object{"version_number": "1"}, true},
		{"template_version", `{"versions":[]}`, object{}, false},
		{"version", `{"number":"1"}`, object{"id": "v"}, true},
		{"repo_file", `[{"id":"f"}]`, object{}, true},
		{"role_attachment", `{"userGroupID":"g","role":{"id":"r"}}`, object{"user_id": "test"}, true},
		{"role_attachment", `{"userGroup":{"id":"g"}}`, object{"user_id": "test"}, true},
		{"mounted_file", `{"writeOnly":true,"value":"hidden"}`, object{"module_id": "m"}, true},
		{"named_webhook_secret_header", `{"secretHeaderKeys":["x"]}`, object{"key": "y"}, false},
		{"aws_role", `{"integrations":{"aws":{"activated":false}}}`, object{}, false},
		{"stack", `{"vendorConfig":{"terraform":{"version":"1"},"opentofu":{"concise":true}},"provider":"GIT"}`, object{}, true},
		{"stack", "null", object{}, false},
	} {
		c := testClient(t, 200, tc.body)
		got, err := c.Lookup(
			ctx,
			Contract{Type: tc.kind, Read: Operation{Method: "GET", Path: "/test"}},
			tc.fields,
		)
		if (err == nil) != tc.ok || tc.ok && got["id"] == nil {
			t.Errorf("%s %v %v", tc.kind, got, err)
		}
		if tc.kind == "mounted_file" && got["content"] != nil {
			t.Error("exposed write-only content")
		}
	}
}

func TestPaginationFailures(t *testing.T) {
	ctx := t.Context()
	for _, body := range []string{`{"items":[],"nextCursor":"again"}`, `{"edges":[],"pageInfo":{"hasNextPage":true}}`, `{}`} {
		c := testClient(t, 200, body)
		if _, err := c.pages(ctx, "/items"); err == nil {
			t.Fatal("accepted invalid page")
		}
		if _, err := c.ListItems(
			ctx,
			"role",
			ListFilters{},
			0,
			[]ListSource{{Path: "/items"}},
		); err == nil {
			t.Fatal("accepted invalid discovery page")
		}
	}
	for _, parents := range []map[string]string{{"stack_id": ""}, {"stack_id": "s", "module_id": "m"}, {"module_id": "m"}, {"stack_id": ".."}} {
		_, err := (Client{}).ListItems(
			ctx,
			"run",
			ListFilters{Parents: parents},
			0,
			[]ListSource{{Parent: "stack_id", Path: "/stacks/{parent}"}},
		)
		if err == nil {
			t.Fatal("invalid scope", parents)
		}
	}
}

func TestRunPolling(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
		ok   bool
	}{{200, `{"state":"FINISHED"}`, true}, {200, `{"state":"FAILED"}`, false}, {403, "{}", false}, {204, "", false}, {0, "", false}} {
		c := testClient(t, tc.code, tc.body)
		err := c.waitRun(t.Context(), "id", object{"wait": object{}})
		if (err == nil) != tc.ok {
			t.Errorf("%d: %v", tc.code, err)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		c := testClient(t, 200, `{"state":"RUNNING"}`)
		ctx, cancel := context.WithTimeout(t.Context(), constants.DefaultPollingInterval*2)
		defer cancel()
		if err := c.waitRun(
			ctx,
			"run",
			object{"wait": object{}},
		); !errors.Is(
			err,
			context.DeadlineExceeded,
		) {
			t.Fatal(err)
		}
	})
}

func TestRequestFailures(t *testing.T) {
	ctx := t.Context()
	var d diag.Diagnostics
	var c Client
	c.Bind(nil, &d)
	c.Bind("invalid", &d)
	if !d.HasError() {
		t.Fatal("accepted invalid client")
	}
	if _, err := c.call(ctx, "GET", "/test", nil); err == nil {
		t.Fatal("accepted missing client")
	}
	for _, tc := range []struct {
		code int
		body string
		path string
	}{{0, "", "/test"}, {202, "{}", "/test"}, {200, "not JSON", "/test"}, {200, "{}", "/{id}"}, {404, `{"status":404,"type":"urn:infraweave:problem:not-found"}`, "/test"}} {
		if _, err := testClient(t, tc.code, tc.body).call(ctx, "GET", tc.path, nil); err == nil {
			t.Fatal(tc)
		}
	}
	if v, err := testClient(t, 204, "").call(ctx, "DELETE", "/test", nil); err != nil || v != nil {
		t.Fatal(v, err)
	}
}

func TestDiscoveryIdentityFields(t *testing.T) {
	integration := object{"id": "app", "integrations": object{"aws": object{"activated": true}}}
	child := object{
		"id":             "child",
		"type":           "ENVIRONMENT_VARIABLE",
		"isModule":       true,
		"stackId":        "mod",
		"policyId":       "policy",
		"dependsOnStack": object{"id": "base"},
		"references":     []any{object{"id": "ref", "inputName": "region"}},
	}
	for _, tc := range []struct {
		kind, parent string
		row          object
		key, value   string
	}{
		{"aws_role", "stack_id", integration, "stack_id", "app"},
		{"aws_role", "module_id", integration, "module_id", "app"},
		{"role_attachment", "user_id", object{"id": "role"}, "user_id", "parent"},
		{"gitlab_integration", "", object{"id": "git", "provider": "GITLAB"}, "id", "git"},
		{"stack_activator", "", integration, "stack_id", "app"},
		{"worker_pool_recycle", "", object{"id": "pool"}, "worker_pool_id", "pool"},
		{"azure_integration_consent", "", object{"id": "azure", "adminConsentProvided": true}, "integration_id", "azure"},
		{"template_deployment", "", object{"id": "deployment", "template": object{"id": "template"}}, "template_id", "template"},
		{"repo_file", "repo_id", object{"filePath": "src/main.tf"}, "path", "src/main.tf"},
		{"environment_variable", "stack_id", object{"config": []any{child}}, "name", "child"},
		{"context_attachment", "context_id", object{"attachedStacks": []any{child}}, "module_id", "mod"},
		{"policy_attachment", "stack_id", object{"attachedPolicies": []any{child}}, "policy_id", "policy"},
		{"stack_dependency", "stack_id", object{"dependsOn": []any{child}}, "depends_on_stack_id", "base"},
		{"stack_dependency_reference", "stack_id", object{"dependsOn": []any{child}}, "input_name", "region"},
	} {
		parentID := "parent"
		if tc.kind == "aws_role" {
			// Account-wide discovery derives the parent ID from each stack or module.
			parentID = ""
		}
		got := listCandidates(tc.kind, tc.parent, parentID, tc.row)
		if len(got) != 1 || got[0].Fields[tc.key] != tc.value {
			t.Errorf("%s: %v", tc.kind, got)
		}
	}
}

func TestWorkerCredentialRotation(t *testing.T) {
	ctx := t.Context()
	c := testClient(t, 200, `{"id":"workers","config":"updated"}`)
	var d diag.Diagnostics
	b := Contract{
		Type: "worker_pool",
		Create: Operation{
			Name:   "create",
			Path:   "/worker-pools",
			Method: "POST",
			Fields: "certificateSigningRequest",
		},
	}
	request := c.Construct(ctx, b, object{"private_key": nil}, nil, &d)
	if d.HasError() {
		t.Fatal(d)
	}
	result, err := c.Write(ctx, request)
	if err != nil || result.Seed["private_key"] == "" || result.Seed["csr"] == "" {
		t.Fatalf("missing generated credentials: %v", err)
	}
	request.old = object{"id": "workers", "csr": result.Seed["csr"]}
	request.fields = object{"csr": "new", "config": nil}
	result, err = c.Write(ctx, request)
	if err != nil || result.Seed["csr"] != "new" || result.Seed["config"] != "updated" {
		t.Fatalf("credential reset failed: %v", err)
	}
	for _, status := range []int{0, 403, 204} {
		if err := testClient(
			t,
			status,
			"",
		).resetWorker(ctx, "workers", "new", object{}); err == nil {
			t.Errorf("accepted status %d", status)
		}
	}
}

func TestInvalidWriteTargets(t *testing.T) {
	ctx := t.Context()
	c := testClient(t, 403, "{}")
	for _, tc := range []struct {
		kind        string
		plan, prior object
		op          Operation
	}{
		{"mounted_file", object{"stack_id": "new"}, object{"stack_id": "old"}, Operation{}},
		{"environment_variable", object{"name": "new"}, object{"name": "old"}, Operation{}},
		{"task", object{}, object{}, Operation{}},
		{"stack", object{"id": ".."}, nil, Operation{Name: "create", Path: "/stacks/{stackId}"}},
		{"stack", object{"space_id": "root"}, nil, Operation{Name: "create", Path: "/stacks", Fields: "space"}},
		{"role_attachment", object{}, nil, Operation{Name: "create", Path: "/bindings", Fields: "role"}},
		{"stack", object{"pulumi": object{}, "opentofu": object{}}, object{}, Operation{Name: "update", Path: "/stacks", Fields: "vendorConfig"}},
	} {
		var d diag.Diagnostics
		if c.Construct(
			ctx,
			Contract{Type: tc.kind, Create: tc.op, Update: tc.op},
			tc.plan,
			tc.prior,
			&d,
		) != nil ||
			!d.HasError() {
			t.Error(tc.kind)
		}
	}
	b := Contract{
		Type:   "stack_destructor",
		Delete: Operation{Name: "delete", Path: "/stacks/{stackId}", Method: "DELETE"},
		Read:   Operation{Path: "/stacks/{stackId}", Method: "GET"},
	}
	for _, input := range []object{{}, {"stack_id": "test", "discard_runs": true}} {
		if err := c.Delete(ctx, b, input); err == nil {
			t.Fatal("accepted invalid destruction")
		}
	}
	if err := testClient(
		t,
		200,
		`{"deleting":false}`,
	).Delete(ctx, b, object{"stack_id": "app"}); err == nil {
		t.Fatal("accepted active stack")
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 2*constants.DefaultPollingInterval)
		defer cancel()
		if err := testClient(
			t,
			200,
			`{"deleting":true}`,
		).Delete(ctx, b, object{"stack_id": "app"}); !errors.Is(
			err,
			context.DeadlineExceeded,
		) {
			t.Fatal(err)
		}
	})
}
