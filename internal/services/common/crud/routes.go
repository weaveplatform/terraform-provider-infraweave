package crud

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

// segment validates and escapes a single REST path parameter.
func segment(s string) (string, error) {
	if s == "" || s == "." || s == ".." {
		return "", fmt.Errorf(
			"resolve REST route: %w",
			resterrors.LocalError("missing or invalid REST identifier"),
		)
	}
	return url.PathEscape(s), nil
}

// roleBinding selects the binding collection for exactly one configured subject.
func roleBinding(m object) (string, string, error) {
	var prefix, key string
	for field, p := range map[string]string{constants.AttrUserID: "user", constants.AttrAPIKeyID: "api-key", constants.AttrStackID: "stack", constants.AttrIDPGroupMappingID: "user-group", constants.AttrFlowsProjectID: "flows-project"} {
		if str(m[field]) != "" {
			if prefix != "" {
				return "", "", fmt.Errorf(
					"resolve REST route: %w",
					resterrors.LocalError("expected one role subject"),
				)
			}
			prefix = p
			key = field
		}
	}
	if prefix == "" {
		return "", "", fmt.Errorf(
			"resolve REST route: %w",
			resterrors.LocalError("role binding requires a subject"),
		)
	}
	return "/" + prefix + "-role-bindings", key, nil
}

// route resolves parent paths, identifiers and query parameters for an operation.
func route(kind string, op Operation, m object) (string, error) {
	path := op.Path
	if kind == "role_attachment" {
		p, _, err := roleBinding(m)
		if err != nil {
			return "", err
		}
		path = strings.Replace(path, "/user-role-bindings", p, 1)
	}
	if kind == "stack_activator" && op.Name == "stackEnable" && m["enabled"] == false {
		path = "/stacks/{stackId}/disable"
	}
	if kind == "environment_variable" || kind == "mounted_file" {
		parents := 0
		for _, k := range []string{constants.AttrContextID, constants.AttrStackID, constants.AttrModuleID} {
			if str(m[k]) != "" {
				parents++
			}
		}
		if parents != 1 {
			return "", fmt.Errorf("resolve REST route: %w", resterrors.LocalError(
				"expected exactly one stack_id, module_id or context_id",
			))
		}
		if str(m[constants.AttrContextID]) != "" {
			path = strings.Replace(path, "/stacks/{stackId}", "/contexts/{contextId}", 1)
		}
	}
	if str(m[constants.AttrModuleID]) != "" && strings.HasPrefix(path, "/stacks/{stackId}") {
		path = strings.Replace(path, "/stacks/{stackId}", "/modules/{moduleId}", 1)
	}
	if kind == "current_stack" {
		m[constants.AttrStackID] = os.Getenv(constants.EnvTerraformStackID)
	}
	if kind == "current_space" {
		m[constants.AttrSpaceID] = os.Getenv(constants.EnvTerraformSpaceID)
	}
	if op.Method == http.MethodGet {
		switch kind {
		case "aws_integration", "azure_integration":
			if first(m, constants.AttrID, constants.AttrIntegrationID) == "" &&
				str(m[constants.AttrName]) != "" {
				return strings.TrimSuffix(
					strings.Split(path, "/{")[0],
					"s",
				) + "-by-name?name=" + url.QueryEscape(
					str(m[constants.AttrName]),
				), nil
			}
		case "aws_integration_attachment_external_id":
			path += "/external-id-for-stack?stackId=" + url.QueryEscape(
				first(m, constants.AttrStackID, constants.AttrModuleID),
			) + fmt.Sprintf(
				"&read=%t&write=%t",
				m["read"] != false,
				m["write"] != false,
			)
		case "environment_variable", "mounted_file":
			path += "?id=" + url.QueryEscape(
				first(m, constants.AttrName, constants.AttrRelativePath),
			)
		case "scheduled_run",
			"scheduled_task",
			"scheduled_delete_stack",
			"stack_dependency",
			"policy_attachment":
			if kind == "stack_dependency" && str(m[constants.AttrDependsOnStackID]) != "" {
				path += "?dependsOnStackId=" + url.QueryEscape(
					str(m[constants.AttrDependsOnStackID]),
				)
				break
			}
			id := first(m, constants.AttrScheduleID, constants.AttrID)
			if v := str(m[kind+"_id"]); v != "" {
				parent, child, ok := strings.Cut(v, "/")
				if !ok {
					parent, child, ok = strings.Cut(v, ":")
				}
				if ok {
					m[constants.AttrStackID] = parent
					id = child
				} else {
					id = v
				}
			}
			if id == "" {
				return "", fmt.Errorf(
					"resolve REST route: %w",
					resterrors.LocalError("missing nested resource ID"),
				)
			}
			path += "?id=" + url.QueryEscape(id)
		case "repo_file":
			path += "?path=" + url.QueryEscape(str(m[constants.AttrPath]))
		}
	}
	return resolvePath(kind, path, m)
}

// resolvePath substitutes escaped resource and parent identifiers.
func resolvePath(kind, path string, m object) (string, error) {
	for strings.Contains(path, "{") {
		left, suffix, _ := strings.Cut(path, "{")
		key, right, _ := strings.Cut(suffix, "}")
		value, _ := convert.Find(m, key)
		id := str(value)
		switch key {
		case "attachmentId":
			id = first(m, constants.AttrAttachmentID, constants.AttrID)
		case "configId":
			id = first(m, constants.AttrName, constants.AttrRelativePath)
		case "awsIntegrationId", "azureIntegrationId", "aiIntegrationId":
			id = first(m, constants.AttrIntegrationID, constants.AttrID)
		case "namedWebhooksIntegrationId", "webhooksIntegrationId":
			id = first(m, constants.AttrWebhookID, constants.AttrID)
		case "savedFilterId":
			id = first(m, "filter_id", constants.AttrID)
		case "scheduledRunId", "scheduledTaskId", "scheduledDeleteId":
			id = first(m, constants.AttrScheduleID, constants.AttrID)
		case "stackId", "moduleId", "contextId", "templateId", "repoId", "workerPoolId":
			if id == "" && normalized(kind)+constants.AttrID != normalized(key) {
				return "", fmt.Errorf(
					"resolve REST route: %w",
					resterrors.LocalError(fmt.Sprintf("missing %s for %s", key, kind)),
				)
			}
		}
		if id == "" {
			id = str(m[constants.AttrID])
		}
		part, err := segment(id)
		if err != nil {
			return "", fmt.Errorf(
				"resolve REST route: %w",
				resterrors.LocalError(fmt.Sprintf("%s requires %s", kind, key)),
			)
		}
		path = left + part + right
	}
	return path, nil
}
