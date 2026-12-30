package crud

import (
	"context"
	"fmt"
	"strings"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/resolvers"
)

// lowerCamel converts an underscore-separated field name to its REST spelling.
func lowerCamel(s string) string {
	words := strings.Split(s, "_")
	for i := 1; i < len(words); i++ {
		if words[i] != "" {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
	}
	return strings.Join(words, "")
}

// nested converts keys in nested blocks and drops unset object fields.
func nested(v any) any {
	if m := obj(v); m != nil {
		out := object{}
		for k, x := range m {
			if x != nil {
				out[lowerCamel(k)] = nested(x)
			}
		}
		return out
	}
	if list := arr(v); list != nil {
		out := []any{}
		for _, x := range list {
			out = append(out, nested(x))
		}
		return out
	}
	return v
}

// block unwraps a single nested block represented as an object or a one-element list.
func block(m object, k string) object {
	if values := arr(m[k]); len(values) > 0 {
		return obj(nested(values[0]))
	}
	return obj(nested(m[k]))
}

// selectFields copies the non-null values accepted by the selected REST operation.
func selectFields(m object, keys []string) object {
	out := object{}
	for _, k := range keys {
		if v, ok := convert.Find(m, k); ok && v != nil {
			out[k] = v
		}
	}
	return out
}

// construct builds the REST body using the operation's field list, defaults and service-specific mappings.
func (c Client) construct(
	ctx context.Context,
	kind string,
	op Operation,
	m object,
	deleting bool,
) (any, error) {
	if op.Fields == "" {
		return nil, nil //nolint:nilnil // Bodyless operations omit the request payload.
	}
	values := requestValues(m)
	if values["space"] == constants.RootSpaceAlias {
		slug, e := resolvers.Parent(ctx, c.SDK, constants.RootSpaceAlias)
		if e != nil {
			return nil, fmt.Errorf("resolve parent: %w", e)
		}
		values["space"] = slug
	}
	defaults := object{
		"labels":                      []any{},
		"teams":                       []any{},
		"roleBindings":                []any{},
		"generateCredentialsInWorker": false,
		"durationSeconds":             constants.DefaultRoleDurationSeconds,
		"manageState":                 constants.DefaultManageState,
		"writeOnly":                   constants.DefaultWriteOnly,
		"read":                        constants.DefaultIntegrationRead,
		"write":                       constants.DefaultIntegrationWrite,
		"priority":                    constants.DefaultPriority,
		"reconcile":                   false,
		"triggerAlways":               false,
		"enabled":                     constants.DefaultEnabled,
		"shouldDeleteResources":       false,
	}
	for k, v := range defaults {
		if values[k] == nil {
			values[k] = v
		}
	}
	switch kind {
	case "environment_variable", "mounted_file":
		values["type"] = string(api.ENVIRONMENTVARIABLE)
		if values["value"] == nil {
			values["value"] = ""
		}
		values[constants.AttrID] = m["name"]
		if kind == "mounted_file" {
			values["type"] = string(api.FILEMOUNT)
			values[constants.AttrID] = m["relative_path"]
			values["value"] = values["content"]
		}
	case "api_key":
		if oidc := block(m, "oidc"); oidc != nil {
			values["oidc"] = oidc
			values["oidcClaimMappings"] = oidc["claimMappings"]
		}
	case "context":
		setContextHooks(values)
	case "stack", "module":
		if err := setVendorConfig(m, values); err != nil {
			return nil, err
		}
	case "idp_group_mapping":
		values["groupName"] = m["name"]
	case "scheduled_run":
		values["runtimeConfig"] = block(m, "runtime_config")
	case "task":
		values["skipInitialization"] = m["init"] == false
	case "run":
		values["runType"] = "TRACKED"
		if m["proposed"] == true {
			values["runType"] = "PROPOSED"
		}
		values["runtimeConfig"] = block(m, "runtime_config")
	case "role_attachment":
		_, key, e := roleBinding(m)
		if e != nil {
			return nil, e
		}
		attr := map[string]string{constants.AttrAPIKeyID: "apiKeyID", constants.AttrUserID: "userID", constants.AttrStackID: "stackID", constants.AttrFlowsProjectID: "flowsProjectID", constants.AttrIDPGroupMappingID: "userGroupID"}[key]
		return object{
			attr:      m[key],
			"roleID":  m["role_id"],
			"spaceID": m[constants.AttrSpaceID],
		}, nil
	case "named_webhook_secret_header":
		values["entries"] = []any{object{"key": m["key"], "value": values["value"]}}
		values["headerKeys"] = []any{m["key"]}
	case "ai_integration":
		setAIProvider(m, values)
	case "repo_file":
		file := selectFields(values, []string{"path", "content", "encrypt", "fileMode"})
		if deleting {
			file = object{"path": m["path"], "delete": true}
		}
		values["files"] = []any{file}
		values["message"] = m["commit_message"]
	case "default_runner_image", "security_email":
		if deleting {
			values["securityEmail"] = ""
			values["publicWorkerPoolRunnerImage"] = ""
			values["privateWorkerPoolRunnerImage"] = ""
		}
	}
	fields := strings.Fields(op.Fields)
	for _, f := range fields {
		if key, keys, ok := strings.Cut(f, ":"); ok {
			values[key] = selectFields(values, strings.Split(keys, ","))
		}
	}
	return selectFields(values, fields), nil
}

// requestValues translates field names and applies write-only overrides.
func requestValues(m object) object {
	values := object{}
	for k, v := range m {
		if v == nil || k == constants.AttrID {
			continue
		}
		if strings.HasSuffix(k, "_wo") {
			continue
		}
		if wo := m[k+"_wo"]; wo != nil {
			v = wo
		}
		values[lowerCamel(k)] = v
	}
	for k, v := range m {
		if strings.HasSuffix(k, "_wo") && v != nil {
			values[lowerCamel(strings.TrimSuffix(k, "_wo"))] = v
		}
	}
	for key, alias := range map[string]string{"spaceId": "space", "workerPoolId": "workerPool", "idpGroups": "teams", "csr": "certificateSigningRequest", "enableLocalPreview": "localPreviewEnabled", "enableSensitiveOutputsUpload": "enableSensitiveOutputUpload", "private": "privateWorkerPoolRunnerImage", "public": "publicWorkerPoolRunnerImage", "email": "securityEmail", "at": "timestampSchedule", "every": "cronSchedule", "deleteResources": "shouldDeleteResources", "versionNumber": "version", "stackLabel": "labelIdentifier", "input": "inputs"} {
		if v := values[key]; v != nil {
			values[alias] = v
		}
	}
	return values
}

// setVendorConfig selects a single repository provider and stack engine.
func setVendorConfig(m, values object) error {
	for key, provider := range map[string]string{"raw_git": string(api.VCSProviderGIT), "gitlab": string(api.VCSProviderGITLAB), "github_enterprise": string(api.VCSProviderGITHUBENTERPRISE), "azure_devops": string(api.VCSProviderAZUREDEVOPS), "bitbucket_cloud": string(api.VCSProviderBITBUCKETCLOUD), "bitbucket_datacenter": string(api.VCSProviderBITBUCKETDATACENTER), "spacelift_repo": string(api.VCSProviderINFRAWEAVE)} {
		if b := block(m, key); b != nil {
			if values["provider"] != nil {
				return fmt.Errorf(
					"construct request: %w",
					resterrors.LocalError("choose one repository provider"),
				)
			}
			values["provider"] = provider
			values["namespace"] = b["namespace"]
			values["repositoryURL"] = b["url"]
			values["vcsIntegrationId"] = b[constants.AttrID]
		}
	}
	vendor := object{}
	for _, key := range []string{"opentofu", "terragrunt", "ansible", "cloudformation", "kubernetes", "pulumi"} {
		if b := block(m, key); b != nil {
			if key == "cloudformation" {
				key = "cloudFormation"
			}
			if key == "opentofu" {
				if val, ok := b["externalStateAccess"]; ok {
					b["externalStateAccessEnabled"] = val
					delete(b, "externalStateAccess")
				}
				if blocks := arr(b["logging"]); len(blocks) > 0 {
					b["concise"] = obj(blocks[0])["concise"]
				}
				delete(b, "logging")
			}
			vendor[key] = b
		}
	}
	if len(vendor) > 1 {
		return fmt.Errorf("construct request: %w", resterrors.LocalError("choose one stack vendor"))
	}
	if len(vendor) == 0 {
		tf := object{}
		for k, v := range map[string]string{"version": "terraform_version", "workspace": "terraform_workspace", "workflowTool": "terraform_workflow_tool", "useSmartSanitization": "terraform_smart_sanitization", "externalStateAccessEnabled": "terraform_external_state_access"} {
			if m[v] != nil {
				tf[k] = m[v]
			}
		}
		vendor["terraform"] = tf
	}
	values["vendorConfig"] = vendor
	return nil
}

// setContextHooks groups before and after commands under the REST hooks object.
func setContextHooks(values object) {
	hooks := object{}
	for k, v := range values {
		if strings.HasPrefix(k, "before") || strings.HasPrefix(k, "after") {
			hooks[k] = v
		}
	}
	if len(hooks) > 0 {
		values["hooks"] = hooks
	}
}

// setAIProvider flattens provider-specific configuration for the integration endpoint.
func setAIProvider(m, values object) {
	for _, key := range []string{"openai", "google", "anthropic", "bedrock"} {
		if b := block(m, key); b != nil {
			values["provider"] = strings.ToUpper(key)
			values["providerConfig"] = b
			values["apiKey"] = b["apiKey"]
		}
	}
}
