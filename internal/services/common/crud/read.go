package crud

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

// one finds a unique object by field value and rejects ambiguous matches.
func one(items []any, key, value string) (object, error) {
	var match object
	for _, item := range items {
		m := obj(item)
		if value == "" || str(m[key]) != value {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf(
				"read resource: %w",
				resterrors.LocalError("ambiguous REST result"),
			)
		}
		match = m
	}
	if match == nil {
		return nil, missing
	}
	return match, nil
}

// byPath resolves a space by its slash-separated ancestry and detects cycles.
func byPath(items []any, path string) (object, error) {
	index := map[string]object{}
	for _, x := range items {
		m := obj(x)
		index[str(m[constants.AttrID])] = m
	}
	var match object
	for _, x := range items {
		m := obj(x)
		p := str(m["name"])
		parent := str(m["parentSpace"])
		for i := 0; parent != ""; i++ {
			if i >= len(items) {
				return nil, fmt.Errorf(
					"read resource: %w",
					resterrors.LocalError("cyclic space hierarchy"),
				)
			}
			ancestor, ok := index[parent]
			if !ok {
				p = ""
				break
			}
			p = str(ancestor["name"]) + "/" + p
			parent = str(ancestor["parentSpace"])
		}
		if p == strings.Trim(path, "/") && p != "" {
			if match != nil {
				return nil, fmt.Errorf(
					"read resource: %w",
					resterrors.LocalError("ambiguous space path"),
				)
			}
			match = m
		}
	}
	if match == nil {
		return nil, missing
	}
	return match, nil
}

// filtered applies Terraform lookup predicates to the visible collection.
func filtered(items []any, m object) []any {
	out := []any{}
next:
	for _, v := range items {
		item := obj(v)
		_, stacks := m["stacks"]
		_, modules := m["modules"]
		if stacks || modules {
			for _, field := range []string{"administrative", "branch", "commit", "labels", "locked", "name", "project_root", "repository", "state", "vendor", "worker_pool"} {
				filter := block(m, field)
				if filter == nil {
					continue
				}
				actual, _ := convert.Lookup(item, field)
				if field == "locked" {
					actual = item["lockedAt"] != nil
				}
				if ref := obj(actual); ref != nil {
					actual = first(ref, constants.AttrID, "sha", "name")
				}
				if equals, ok := filter["equals"]; ok && equals != actual {
					continue next
				}
				if candidates := arr(filter["anyOf"]); len(candidates) > 0 {
					match := false
					for _, candidate := range candidates {
						if actual == candidate || slices.Contains(arr(actual), candidate) {
							match = true
							break
						}
					}
					if !match {
						continue next
					}
				}
			}
		} else {
			for _, label := range arr(m["labels"]) {
				if !slices.Contains(arr(item["labels"]), label) {
					continue next
				}
			}
		}
		for k, field := range map[string]string{"type": "type", "filter_name": "name", "filter_type": "type", "ai_provider": "provider", constants.AttrSpaceID: "space"} {
			if str(m[k]) != "" && str(m[k]) != str(item[field]) {
				continue next
			}
		}
		out = append(out, v)
	}
	return out
}

// fetch resolves the lookup route and extracts the requested object or collection.
func (c Client) fetch(ctx context.Context, b Contract, m object) (object, error) {
	kind := b.Type
	switch kind {
	case "stack_dependency_reference":
		// The reference object only carries its dependency ID. Resolve the owner
		// from the visible stack graph instead of treating that ID as a stack.
		items, e := c.pages(ctx, "/stacks")
		if e != nil {
			return nil, e
		}
		for _, stack := range items {
			for _, entry := range arr(obj(stack)["dependsOn"]) {
				dep := obj(entry)
				if dep[constants.AttrID] == m[constants.AttrStackDependencyID] {
					return one(arr(dep["references"]), "inputName", str(m["input_name"]))
				}
			}
		}
		return nil, missing
	case "account", "default_runner_image":
		paths := map[string]string{
			constants.AttrID: "/id",
			"name":           "/name",
			"aws_account_id": "/installation-aws-account-id",
			"tier":           "/tier",
		}
		if kind == "default_runner_image" {
			paths = map[string]string{
				"private": "/default-private-worker-pool-runner-image",
				"public":  "/default-public-worker-pool-runner-image",
			}
		}
		result := object{constants.AttrID: kind}
		for key, p := range paths {
			v, e := c.call(ctx, http.MethodGet, p, nil)
			if e != nil {
				return nil, e
			}
			result[key] = v
		}
		return result, nil
	case "tool_versions":
		p := map[string]string{"OPEN_TOFU": "/open-tofu-versions", "TERRAFORM_FOSS": "/terraform-versions", "KUBECTL": "/kubectl-versions", "TERRAGRUNT": "/terragrunt-versions"}[str(m["tool"])]
		if p == "" {
			return nil, fmt.Errorf("read resource: %w", resterrors.LocalError("unknown tool"))
		}
		v, e := c.call(ctx, http.MethodGet, p, nil)
		return object{constants.AttrID: m["tool"], "versions": v}, e
	case "role", "user", "idp_group_mapping":
		if first(m, constants.AttrID, "role_id") == "" {
			p := map[string]string{"role": "/roles", "user": "/managed-users", "idp_group_mapping": "/managed-user-groups"}[kind]
			key := map[string]string{"role": "slug", "user": "username", "idp_group_mapping": "groupName"}[kind]
			items, e := c.pages(ctx, p)
			if e != nil {
				return nil, e
			}
			value := str(m[key])
			if key == "groupName" {
				value = str(m["name"])
			}
			return one(items, key, value)
		}
	case "azure_devops_integration",
		"gitlab_integration",
		"github_enterprise_integration",
		"bitbucket_cloud_integration",
		"bitbucket_datacenter_integration":
		if str(m[constants.AttrID]) == "" {
			items, e := c.pages(ctx, strings.Split(b.Read.Path, "/{")[0])
			if e != nil {
				return nil, e
			}
			for _, x := range items {
				if obj(x)["isDefault"] == true {
					return obj(x), nil
				}
			}
			if len(items) == 1 {
				return obj(items[0]), nil
			}
			return nil, missing
		}
	}
	return c.fetchRoute(ctx, b, m)
}

// fetchRoute resolves the resource path and reads a collection or an individual object.
func (c Client) fetchRoute(ctx context.Context, b Contract, m object) (object, error) {
	kind := b.Type
	p, e := route(kind, b.Read, m)
	if e != nil {
		return nil, e
	}
	switch kind {
	case "spaces",
		"space_by_path",
		"contexts",
		"stacks",
		"modules",
		"policies",
		"repos",
		"ai_integrations",
		"aws_integrations",
		"azure_integrations",
		"saved_filters",
		"worker_pools",
		"vcs_agent_pools",
		"role_actions":
		items, e := c.pages(ctx, p)
		if e != nil {
			return nil, e
		}
		if kind == "space_by_path" {
			return byPath(items, str(m["space_path"]))
		}
		if kind == "role_actions" {
			actions := []any{}
			for _, v := range items {
				if obj(v)["disabled"] != true {
					actions = append(actions, obj(v)["action"])
				}
			}
			return object{constants.AttrID: kind, "actions": actions}, nil
		}
		key := kind
		if strings.HasSuffix(kind, "_integrations") {
			key = "integrations"
		}
		if kind == "saved_filters" {
			key = "filters"
		}
		idField := map[string]string{"spaces": constants.AttrSpaceID, "contexts": constants.AttrContextID, "stacks": constants.AttrStackID, "modules": constants.AttrModuleID, "repos": constants.AttrRepoID, "worker_pools": constants.AttrWorkerPoolID, "vcs_agent_pools": "vcs_agent_pool_id", "integrations": constants.AttrIntegrationID}[key]
		if idField != "" {
			for _, item := range items {
				if x := obj(item); x != nil {
					x[idField] = x[constants.AttrID]
				}
			}
		}
		return object{constants.AttrID: kind, key: filtered(items, m)}, nil
	}
	return c.fetchObject(ctx, kind, p, m)
}

// fetchObject decodes an individual response and handles scalar endpoints.
func (c Client) fetchObject(ctx context.Context, kind, p string, m object) (object, error) {
	// Version identities address children directly. The parent response does not embed versions.
	if kind == "version" || kind == "template_version" {
		if versionID := first(m, "version_id", constants.AttrID); versionID != "" {
			suffix := "/version"
			if kind == "template_version" {
				suffix = "/template-version"
			}
			p += suffix + "?id=" + url.QueryEscape(versionID)
		}
	}
	data, e := c.call(ctx, http.MethodGet, p, nil)
	if e != nil {
		return nil, e
	}
	v := obj(data)
	switch kind {
	case "gitlab_webhook_endpoint":
		return object{constants.AttrID: kind, "webhook_endpoint": data}, nil
	case "security_email":
		return object{constants.AttrID: kind, "email": data}, nil
	case "ips":
		cidrs := []any{}
		for _, ip := range arr(data) {
			cidrs = append(cidrs, str(ip)+"/32")
		}
		ipv6, e := c.call(ctx, http.MethodGet, "/outgoing-ipv6-cidrs", nil)
		return object{constants.AttrID: kind, "ips": data, "cidrs": cidrs, "ipv6_cidrs": ipv6}, e
	case "repo_file":
		if list := arr(data); len(list) > 0 {
			v = obj(list[0])
		}
	}
	if v == nil {
		return nil, fmt.Errorf("read resource: %w", resterrors.LocalError("expected REST object"))
	}
	return projectObject(kind, m, v)
}

// projectObject selects the requested child and translates nested REST fields.
func projectObject(kind string, m, v object) (object, error) {
	switch kind {
	case "context_attachment", "azure_integration_attachment", "aws_integration_attachment":
		a, e := one(
			arr(v["attachedStacks"]),
			"stackId",
			first(m, constants.AttrStackID, constants.AttrModuleID),
		)
		if e != nil {
			return nil, e
		}
		a[constants.AttrAttachmentID] = a[constants.AttrID]
		return a, nil
	case "drift_detection",
		"aws_role",
		"stack_aws_role",
		"gcp_service_account",
		"stack_gcp_service_account",
		"webhook":
		i := obj(v["integrations"])
		if kind == "webhook" {
			return one(
				arr(i["webhooks"]),
				constants.AttrID,
				first(m, constants.AttrWebhookID, constants.AttrID),
			)
		}
		key := "aws"
		if strings.Contains(kind, "gcp") {
			key = "gcp"
		} else if kind == "drift_detection" {
			key = "driftDetection"
		}
		a := obj(i[key])
		if a == nil || a["activated"] == false {
			return nil, missing
		}
		if key == "aws" {
			a["role_arn"] = first(a, "assumedRoleArn", "assumedRoleARN")
		}
		a[constants.AttrID] = v[constants.AttrID]
		return a, nil
	case "environment_variable", "mounted_file":
		if kind == "mounted_file" {
			v["content"] = v["value"]
			v["relative_path"] = v[constants.AttrID]
		} else {
			v["name"] = v[constants.AttrID]
		}
		if v["writeOnly"] == true {
			delete(v, "value")
			delete(v, "content")
		}
	case "template_version", "version":
		if first(m, "version_id", constants.AttrID) != "" {
			if kind == "version" {
				if number := str(v["number"]); number != "" {
					v["version_number"] = number
				}
			}
			return v, nil
		}
		if n := str(m["version_number"]); n != "" {
			return one(arr(v["versions"]), "versionNumber", n)
		}
		return one(arr(v["versions"]), constants.AttrID, first(m, "version_id", constants.AttrID))
	default:
		return projectResource(kind, m, v)
	}
	return v, nil
}

// projectResource expands resource-specific settings into Terraform fields.
func projectResource(kind string, m, v object) (object, error) {
	switch kind {
	case "stack_activator":
		v["enabled"] = v["isDisabled"] == false
	case "role_attachment":
		if group := first(v, "userGroupID", "userGroupId"); group != "" {
			v[constants.AttrIDPGroupMappingID] = group
		} else if group := str(obj(v["userGroup"])[constants.AttrID]); group != "" {
			v[constants.AttrIDPGroupMappingID] = group
		}
		for _, key := range []string{"role", "space", "stack", "apiKey", "user"} {
			if id := obj(v[key])[constants.AttrID]; id != nil {
				v[key+"ID"] = id
			}
		}
	case "idp_group_mapping":
		v["name"] = v["groupName"]
	case "named_webhook_secret_header":
		keys, ok := v["secretHeaderKeys"].([]any)
		if !ok {
			keys, ok = v["secretHeaders"].([]any)
		}
		if ok && !slices.Contains(keys, m["key"]) {
			return nil, missing
		}
	case "scheduled_run", "scheduled_task", "scheduled_delete_stack":
		v[constants.AttrStackID] = m[constants.AttrStackID]
		v[constants.AttrScheduleID] = v[constants.AttrID]
	case "stack", "current_stack", "module":
		for _, key := range []string{"terraform", "opentofu", "terragrunt", "ansible", "cloudFormation", "pulumi", "kubernetes"} {
			config := obj(obj(v["vendorConfig"])[key])
			if config == nil {
				continue
			}
			if key == "terraform" {
				for _, field := range []string{"version", "workspace", "workflowTool"} {
					v["terraform"+strings.ToUpper(field[:1])+field[1:]] = config[field]
				}
				continue
			}
			if key == "opentofu" {
				config["external_state_access"] = config["externalStateAccessEnabled"]
				if concise := config["concise"]; concise != nil {
					config["logging"] = object{"concise": concise}
				}
			}
			v[key] = config
		}
		if v["provider"] == string(api.VCSProviderGIT) {
			v["raw_git"] = object{"namespace": v["namespace"], "url": v["repositoryURL"]}
		}

		v["manage_state"] = v["managesStateFile"]
	}
	return v, nil
}

// Lookup reads a data source and supplies a stable ID for responses without one.
func (c Client) Lookup(ctx context.Context, b Contract, m object) (object, error) {
	remote, err := c.fetch(ctx, b, m)
	if err == nil && remote[constants.AttrID] == nil {
		remote[constants.AttrID] = b.Type
	}
	return remote, err
}

// Refresh reconciles a managed object with its prior identity. The caller handles REST failures.
func (c Client) Refresh(ctx context.Context, b Contract, m object) (object, error) {
	remote, err := c.fetch(ctx, b, m)
	if err != nil {
		return nil, err
	}
	switch b.Type {
	case "context_attachment",
		"policy_attachment",
		"aws_integration_attachment",
		"azure_integration_attachment",
		"stack_dependency",
		"stack_dependency_reference":
		if id := str(remote[constants.AttrID]); id != "" {
			m[constants.AttrID] = id
		}
	}
	if m[constants.AttrSpaceID] == constants.RootSpaceAlias {
		remote[constants.AttrSpaceID] = constants.RootSpaceAlias
	}
	for key, def := range map[string]any{"manage_state": constants.DefaultManageState, "write_only": constants.DefaultWriteOnly, "priority": json.Number(strconv.Itoa(constants.DefaultPriority)), "read": constants.DefaultIntegrationRead, "write": constants.DefaultIntegrationWrite, "duration_seconds": json.Number(strconv.Itoa(constants.DefaultRoleDurationSeconds)), "enabled": constants.DefaultEnabled} {
		if m[key] == nil {
			if actual, ok := convert.Lookup(remote, key); ok && actual == def {
				remote[key] = nil
			}
		}
	}
	remote[constants.AttrID] = m[constants.AttrID]
	return remote, nil
}
