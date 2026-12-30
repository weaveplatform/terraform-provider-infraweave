package crud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tf "github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

var (
	errCollection      = errors.New("no Infraweave collection for parent")
	errListResponse    = errors.New("unexpected REST response")
	errMultipleParents = errors.New("select only one parent identifier")
	errMissingParent   = errors.New("provide a parent identifier")
	errRepeatedCursor  = errors.New("repeated list cursor")
	errMissingCursor   = errors.New("search response missing end cursor")
)

type ListFilters struct {
	ID, Name string
	Parents  map[string]string
}
type ListItem struct {
	DisplayName string
	Fields      map[string]any
}

// StreamResults returns identities and optionally hydrates state through the managed resource.
func (c Client) StreamResults(
	ctx context.Context,
	q list.ListRequest,
	items []ListItem,
	newResource func() resource.Resource,
) func(func(list.ListResult) bool) {
	return func(push func(list.ListResult) bool) {
		var managed resource.Resource
		if q.IncludeResource {
			managed = newResource()
			var config resource.ConfigureResponse
			managed.(resource.ResourceWithConfigure).Configure(
				ctx,
				resource.ConfigureRequest{ProviderData: c.SDK},
				&config,
			)
			if config.Diagnostics.HasError() {
				push(list.ListResult{Diagnostics: config.Diagnostics})
				return
			}
		}
		for _, item := range items {
			if ctx.Err() != nil {
				return
			}
			result := q.NewListResult(ctx)
			result.DisplayName = item.DisplayName
			result.Diagnostics.Append(SetIdentity(ctx, result.Identity, item.Fields)...)
			if managed != nil && !result.Diagnostics.HasError() {
				state := tfsdk.State{
					Schema: q.ResourceSchema,
					Raw:    tf.NewValue(q.ResourceSchema.Type().TerraformType(ctx), nil),
				}
				imp := resource.ImportStateResponse{State: state, Identity: result.Identity}
				managed.(resource.ResourceWithImportState).ImportState(
					ctx,
					resource.ImportStateRequest{Identity: result.Identity},
					&imp,
				)
				result.Diagnostics.Append(imp.Diagnostics...)
				if !result.Diagnostics.HasError() {
					read := resource.ReadResponse{State: imp.State, Identity: imp.Identity}
					managed.Read(
						ctx,
						resource.ReadRequest{State: imp.State, Identity: imp.Identity},
						&read,
					)
					result.Diagnostics.Append(read.Diagnostics...)
					if !result.Diagnostics.HasError() && read.State.Raw.IsNull() {
						continue
					}
					result.Resource.Raw = read.State.Raw
					result.Identity = read.Identity
				}
			}
			if !push(result) || result.Diagnostics.HasError() {
				return
			}
		}
	}
}

// ListSource describes one collection, search endpoint or parent document.
type ListSource struct {
	Path, Parent string
	Mode         constants.ListMode
}

// ListItems follows each applicable source until the query limit is reached.
func (c Client) ListItems(
	ctx context.Context,
	kind string,
	f ListFilters,
	limit int64,
	sources []ListSource,
) ([]ListItem, error) {
	parent, id := "", ""
	for k, v := range f.Parents {
		if v == "" {
			continue
		}
		if parent != "" {
			return nil, errMultipleParents
		}
		parent, id = k, v
	}
	if len(f.Parents) > 0 && parent == "" {
		return nil, errMissingParent
	}
	var items []ListItem
	matched := false
	for _, source := range sources {
		if parent != "" && source.Parent != parent {
			continue
		}
		matched = true
		collection := source.Path
		if strings.Contains(collection, "{parent}") {
			part, err := segment(id)
			if err != nil {
				return nil, err
			}
			collection = strings.Replace(collection, "{parent}", part, 1)
		}
		seen := map[string]bool{}
		cursor := ""
		for {
			rows, next, err := c.listPage(ctx, collection, source.Mode, cursor)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				for _, item := range listCandidates(kind, source.Parent, id, obj(row)) {
					if !f.matches(item) {
						continue
					}
					items = append(items, item)
					if limit > 0 && int64(len(items)) >= limit {
						return items, nil
					}
				}
			}
			if next == "" {
				break
			}
			if seen[next] {
				return nil, errRepeatedCursor
			}
			seen[next] = true
			cursor = next
		}
	}
	if !matched {
		return nil, fmt.Errorf("%w %s", errCollection, parent)
	}
	return items, nil
}

// listPage decodes REST arrays, cursor pages, search connections and embedded collections.
func (c Client) listPage(
	ctx context.Context,
	path string,
	mode constants.ListMode,
	cursor string,
) ([]any, string, error) {
	method := http.MethodGet
	input := object{"first": constants.DefaultSearchPageSize}
	if cursor != "" {
		input["after"] = cursor
	}
	var body any
	switch mode {
	case constants.ListModeSearch:
		method = http.MethodPost
		body = input
	case constants.ListModeFiles:
		method = http.MethodPost
		body = object{"input": input}
	case constants.ListModeQuery:
		b, _ := json.Marshal(input)
		path += "?input=" + url.QueryEscape(string(b))
	default:
		if cursor != "" {
			path += "?" + constants.CursorParameter + "=" + url.QueryEscape(cursor)
		}
	}
	raw, err := c.call(ctx, method, path, body)
	if err != nil {
		return nil, "", err
	}
	if mode == constants.ListModeSingle || mode == constants.ListModeEmbedded {
		if raw == nil || raw == "" {
			return nil, "", nil
		}
		return []any{raw}, "", nil
	}
	if rows, ok := raw.([]any); ok {
		return rows, "", nil
	}
	page := obj(raw)
	if rows, ok := page[constants.ItemsField].([]any); ok {
		return rows, str(page[constants.NextCursorField]), nil
	}
	if edges, ok := page["edges"].([]any); ok {
		var rows []any
		for _, e := range edges {
			rows = append(rows, obj(e)["node"])
		}
		info := obj(page[constants.PageInfoField])
		if info[constants.HasNextPageField] == true {
			if str(info[constants.EndCursorField]) == "" {
				return nil, "", errMissingCursor
			}
			return rows, str(info[constants.EndCursorField]), nil
		}
		return rows, "", nil
	}
	return nil, "", fmt.Errorf("%w for %s", errListResponse, mode)
}

// listCandidates derives only identity fields and display names, never credentials or state.
func listCandidates(kind, parent, id string, row object) []ListItem {
	var items []ListItem
	add := func(v, fields object) {
		if parent != "" && id != "" && kind != "stack_dependency_reference" {
			fields[parent] = id
		}
		remote := object{constants.AttrID: first(v, constants.AttrID, "ulid", "runId")}
		fields[constants.AttrID] = identity(kind, fields, remote)
		if key := remote[constants.AttrScheduleID]; key != nil {
			fields[constants.AttrScheduleID] = key
		}
		name := first(
			v,
			constants.AttrName,
			"displayName",
			"slug",
			"stackName",
			"policyName",
			"versionNumber",
			"filePath",
			"inputName",
			constants.AttrID,
		)
		if name == "" {
			name = str(fields[constants.AttrID])
		}
		items = append(items, ListItem{DisplayName: name, Fields: fields})
	}
	switch kind {
	case "role_attachment":
		if parent == constants.AttrFlowsProjectID {
			if row[constants.AttrID] == id {
				for _, binding := range arr(row["roleBindings"]) {
					add(obj(binding), object{})
				}
			}
		} else {
			add(row, object{})
		}
	case "scheduled_run",
		"scheduled_task",
		"scheduled_delete_stack",
		"policy_attachment",
		"stack_dependency",
		"stack_dependency_reference",
		"context_attachment",
		"aws_integration_attachment",
		"azure_integration_attachment",
		"environment_variable",
		"mounted_file",
		"webhook",
		"named_webhook_secret_header":
		addEmbedded(kind, row, add)
	case "aws_role",
		"stack_aws_role",
		"gcp_service_account",
		"stack_gcp_service_account",
		"drift_detection":
		key := map[string]string{"aws_role": "aws", "stack_aws_role": "aws", "gcp_service_account": "gcp", "stack_gcp_service_account": "gcp", "drift_detection": "driftDetection"}[kind]
		if integration := obj(
			obj(row["integrations"])[key],
		); integration != nil && integration["activated"] != false &&
			integration["deleted"] != true {
			field := constants.AttrStackID
			if parent == constants.AttrModuleID {
				field = constants.AttrModuleID
			}
			add(row, object{field: row[constants.AttrID]})
		}
	case "gitlab_integration", "azure_devops_integration", "bitbucket_datacenter_integration":
		if row["provider"] == map[string]string{"gitlab_integration": string(api.VCSProviderGITLAB), "azure_devops_integration": string(api.VCSProviderAZUREDEVOPS), "bitbucket_datacenter_integration": string(api.VCSProviderBITBUCKETDATACENTER)}[kind] {
			add(row, object{})
		}
	case "stack_activator", "stack_destructor":
		add(row, object{constants.AttrStackID: row[constants.AttrID]})
	case "worker_pool_recycle":
		add(row, object{constants.AttrWorkerPoolID: row[constants.AttrID]})
	case "azure_integration_consent":
		if row["adminConsentProvided"] == true {
			add(row, object{constants.AttrIntegrationID: row[constants.AttrID]})
		}
	case "template_deployment":
		add(row, object{constants.AttrTemplateID: obj(row["template"])[constants.AttrID]})
	case "repo_file":
		if row["isDeleted"] != true {
			add(row, object{constants.AttrPath: row["filePath"]})
		}
	default:
		add(row, object{})
	}
	return items
}

// matches applies exact filters before the Terraform query limit.
func (f ListFilters) matches(item ListItem) bool {
	id := str(item.Fields[constants.AttrID])
	return id != "" && (f.ID == "" || id == f.ID) && (f.Name == "" || item.DisplayName == f.Name)
}

// addEmbedded extracts scoped identities from a parent response.
func addEmbedded(kind string, row object, add func(object, object)) {
	key := map[string]string{"scheduled_run": "scheduledRuns", "scheduled_task": "scheduledTasks", "scheduled_delete_stack": "scheduledDeletes", "policy_attachment": "attachedPolicies", "stack_dependency": "dependsOn", "stack_dependency_reference": "dependsOn", "environment_variable": "config", "mounted_file": "config", "named_webhook_secret_header": "secretHeaderKeys", "webhook": "webhooks"}[kind]
	if key == "" {
		key = "attachedStacks"
	}
	if kind == "webhook" {
		row = obj(row["integrations"])
	}
	entries := arr(row[key])
	if kind == "named_webhook_secret_header" && entries == nil {
		entries = arr(row["secretHeaders"])
	}
	for _, entry := range entries {
		v := obj(entry)
		fields := object{}
		switch kind {
		case "environment_variable", "mounted_file":
			switch {
			case kind == "environment_variable" && v["type"] == string(api.ENVIRONMENTVARIABLE):
				fields[constants.AttrName] = v[constants.AttrID]
			case kind == "mounted_file" && v["type"] == string(api.FILEMOUNT):
				fields[constants.AttrRelativePath] = v[constants.AttrID]
			default:
				continue
			}
		case "context_attachment", "azure_integration_attachment", "aws_integration_attachment":
			target := constants.AttrStackID
			if v["isModule"] == true {
				target = constants.AttrModuleID
			}
			fields[target] = v["stackId"]
		case "policy_attachment":
			fields[constants.AttrPolicyID] = v["policyId"]
		case "stack_dependency":
			fields[constants.AttrDependsOnStackID] = obj(v["dependsOnStack"])[constants.AttrID]
		case "stack_dependency_reference":
			for _, ref := range arr(v["references"]) {
				add(
					obj(ref),
					object{
						constants.AttrStackDependencyID: v[constants.AttrID],
						constants.AttrInputName:         obj(ref)["inputName"],
					},
				)
			}
			continue
		case "named_webhook_secret_header":
			fields[constants.AttrKey] = entry
			v = object{constants.AttrName: entry}
		}
		add(v, fields)
	}
}
