package crud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
)

// identity derives the Terraform ID from the response and any required parent identifiers.
func identity(kind string, m, v object) string {
	id := first(v, constants.AttrID, "ulid", "attachmentId", "runId")
	switch kind {
	case "environment_variable", "mounted_file":
		for _, parent := range []string{"context", "stack", "module"} {
			if p := str(m[parent+"_id"]); p != "" {
				return parent + constants.ImportIDSeparator + p + constants.ImportIDSeparator + first(
					m,
					constants.AttrName,
					constants.AttrRelativePath,
				)
			}
		}
	case "scheduled_run", "scheduled_task", "scheduled_delete_stack":
		if id != "" {
			v[constants.AttrScheduleID] = id
			return str(m[constants.AttrStackID]) + constants.ImportIDSeparator + id
		}
	case "security_email", "audit_trail_webhook", "default_runner_image":
		return kind
	case "named_webhook_secret_header":
		return str(
			m[constants.AttrWebhookID],
		) + constants.ImportIDSeparator + str(
			m[constants.AttrKey],
		)
	case "stack_destructor",
		"stack_activator",
		"drift_detection",
		"aws_role",
		"stack_aws_role",
		"gcp_service_account",
		"stack_gcp_service_account":
		return first(m, constants.AttrStackID, constants.AttrModuleID)
	case "worker_pool_recycle":
		return constants.WorkerPoolRecyclePrefix + str(m[constants.AttrWorkerPoolID])
	case "azure_integration_consent":
		return str(m[constants.AttrIntegrationID])
	case "repo_file":
		return str(
			m[constants.AttrRepoID],
		) + constants.ImportIDSeparator + str(
			m[constants.AttrPath],
		)
	}
	return id
}

// Request carries the prepared REST body and the local inputs needed to
// identify the result. Only body is serialized to the server.
type Request struct {
	contract           Contract
	op                 Operation
	fields, old        object
	target, privateKey string
	body               any
}

// Body returns only the final REST payload, excluding local state and generated credentials.
func (r *Request) Body() any { return r.body }

// Construct prepares a create or update request and checks whether the target identity has changed.
func (c Client) Construct(
	ctx context.Context,
	b Contract,
	m, old object,
	d *diag.Diagnostics,
) *Request {
	op := b.Create
	if old != nil {
		op = b.Update
		m[constants.AttrID] = old[constants.AttrID]
		for _, key := range []string{constants.AttrScheduleID, constants.AttrAttachmentID} {
			if old[key] != nil {
				m[key] = old[key]
			}
		}
		for _, k := range []string{constants.AttrStackID, constants.AttrContextID, constants.AttrModuleID, constants.AttrIntegrationID, constants.AttrTemplateID, constants.AttrStackDependencyID, constants.AttrWebhookID, constants.AttrRepoID, constants.AttrRelativePath, constants.AttrPath} {
			if old[k] != nil && m[k] != old[k] {
				d.AddError("Cannot move "+b.Type, "Changing "+k+" requires replacement.")
				return nil
			}
		}
		if b.Type == "environment_variable" && m[constants.AttrName] != old[constants.AttrName] {
			d.AddError("Cannot rename variable", "Changing name requires replacement.")
			return nil
		}
		if op.Name == "" && b.Type != "stack_destructor" {
			d.AddError("Replacement required", "This resource has no update operation.")
			return nil
		}
	}
	var privateKey string
	if b.Type == "worker_pool" && old == nil && m["csr"] == nil {
		csr, key, e := workerCredentials()
		if e != nil {
			d.AddError("Cannot generate worker credentials", e.Error())
			return nil
		}
		m["csr"] = csr
		privateKey = key
	}
	req := &Request{contract: b, op: op, fields: m, old: old, privateKey: privateKey}
	if op.Name != "" {
		p, e := route(b.Type, op, m)
		if e != nil {
			d.AddError("Invalid REST identifier", e.Error())
			return nil
		}
		body, e := c.construct(ctx, b.Type, op, m, false)
		if e != nil {
			operation := constants.TfOperationCreate
			if old != nil {
				operation = constants.TfOperationUpdate
			}
			resterrors.Report(ctx, e, d, operation, []string{"SPACE_READ"})
			return nil
		}
		req.target = p
		req.body = body
	}
	return req
}

// WriteResult carries only the identity, routing keys and credentials needed
// before Read can retrieve the resource. Never use the write body as state.
type WriteResult struct {
	ID   string
	Seed map[string]string
}

// Write executes a prepared request and retains identity and one-time credentials across updates.
func (c Client) Write(ctx context.Context, req *Request) (*WriteResult, error) {
	b, op, m, old, privateKey := req.contract, req.op, req.fields, req.old, req.privateKey
	v := object{}
	if op.Name != "" {
		data, e := c.call(ctx, op.Method, req.target, req.body)
		if e != nil {
			return nil, e
		}
		if obj(data) != nil {
			v = obj(data)
		} else if str(data) != "" {
			v[constants.AttrID] = data
		}
	}
	if b.Type == "worker_pool" {
		if privateKey != "" {
			v["private_key"] = privateKey
			v["csr"] = m["csr"]
		}
		if old != nil {
			v["csr"] = old["csr"]
			if m["csr"] != nil && m["csr"] != old["csr"] {
				if err := c.resetWorker(
					ctx,
					str(old[constants.AttrID]),
					str(m["csr"]),
					v,
				); err != nil {
					return nil, err
				}
			}
		}
	}
	id := identity(b.Type, m, v)
	if old != nil {
		id = str(old[constants.AttrID])
	}
	if id == "" {
		return nil, fmt.Errorf("write resource: %w", resterrors.LocalError(
			op.Name+" returned no identifier. Inspect the remote object before retrying.",
		))
	}
	result := &WriteResult{ID: id, Seed: map[string]string{}}
	for _, key := range []string{constants.AttrScheduleID, constants.AttrAttachmentID, "secret", "private_key", "config", "csr", "webhook_secret", "webhook_password"} {
		if _, exists := m[key]; !exists {
			continue
		}
		value, found := convert.Lookup(v, key)
		if !found {
			value = old[key]
		}
		if key == constants.AttrAttachmentID && value == nil {
			value = id
		}
		if text, ok := value.(string); ok {
			result.Seed[key] = text
		}
	}
	return result, nil
}

// Wait applies the configured completion policy to a run or task after its identity is saved.
func (c Client) Wait(ctx context.Context, req *Request, result *WriteResult) error {
	if req.contract.Type == "run" || req.contract.Type == "task" {
		return c.waitRun(ctx, result.ID, req.fields)
	}
	return nil
}

// Delete verifies ambiguous missing-object responses before reporting success.
func (c Client) Delete(ctx context.Context, b Contract, m object) error {
	if b.Delete.Name == "" || b.Type == "stack_activator" ||
		b.Type == "stack_destructor" && m["deactivated"] == true {
		return nil
	}
	p, err := route(b.Type, b.Delete, m)
	if err != nil {
		return fmt.Errorf(
			"write resource: %w",
			resterrors.LocalError("Invalid delete target: "+err.Error()),
		)
	}
	if b.Type == "stack_destructor" {
		if m["discard_runs"] == true {
			if _, err = c.call(ctx, http.MethodPost, p+"/runs/discard-all", object{}); err != nil {
				return fmt.Errorf("delete resource: %w", resterrors.Dependency(err))
			}
		}
		p += "?destroyResources=true"
	}
	body, err := c.construct(ctx, b.Type, b.Delete, m, true)
	if err != nil {
		return fmt.Errorf("delete resource: %w", resterrors.Dependency(err))
	}
	_, err = c.call(ctx, b.Delete.Method, p, body)
	if errors.Is(err, missing) {
		// An absent route and an absent object can both return 404.
		if b.Delete.Method != http.MethodDelete {
			return fmt.Errorf("write resource: %w", resterrors.StatusError(http.StatusNotFound))
		}
		if _, check := c.fetch(ctx, b, m); !errors.Is(check, missing) {
			if check != nil {
				return fmt.Errorf("delete resource: %w", resterrors.Dependency(check))
			}
			return fmt.Errorf("write resource: %w", resterrors.StatusError(http.StatusNotFound))
		}
	}
	if err != nil || b.Type != "stack_destructor" {
		return err
	}
	for {
		v, err := c.fetch(ctx, b, m)
		if err != nil {
			return err
		}
		if v["deleting"] != true {
			return fmt.Errorf(
				"write resource: %w",
				resterrors.LocalError("Stack still exists and is not marked for deletion."),
			)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("delete resource: %w", ctx.Err())
		case <-time.After(constants.DefaultPollingInterval):
		}
	}
}

// ImportState parses the import identifier and seeds the attributes needed for the first refresh.
func (c Client) ImportState(
	ctx context.Context,
	b Contract,
	q resource.ImportStateRequest,
	r *resource.ImportStateResponse,
) {
	parts := strings.SplitN(q.ID, constants.ImportIDSeparator, constants.ImportIDMaxParts)
	fields := object{constants.AttrID: q.ID}
	invalid := func() { r.Diagnostics.AddError("Invalid import ID", "Check the import format for infraweave_"+b.Type) }
	if q.ID == "" {
		invalid()
		return
	}
	switch b.Type {
	case "template_version":
		if len(q.ID) < constants.ImportULIDLength+2 ||
			q.ID[len(q.ID)-constants.ImportULIDLength-1] != '-' {
			invalid()
			return
		}
		fields[constants.AttrTemplateID] = q.ID[:len(q.ID)-constants.ImportULIDLength-1]
		fields[constants.AttrID] = q.ID[len(q.ID)-constants.ImportULIDLength:]
	case "task":
		if len(parts) != 2 {
			invalid()
			return
		}
		fields[constants.AttrStackID] = parts[0]
		fields[constants.AttrID] = parts[1]
	case "role_attachment":
		if !c.importRoleBinding(ctx, parts, fields, r, invalid) {
			return
		}
	case "stack_dependency_reference":
		if len(parts) != 3 {
			invalid()
			return
		}
		owner, e := segment(parts[0])
		if e != nil {
			invalid()
			return
		}
		data, e := c.call(
			ctx,
			http.MethodGet,
			"/stacks/"+owner+"/dependency?dependsOnStackId="+url.QueryEscape(parts[1]),
			nil,
		)
		if e != nil {
			r.Diagnostics.AddError("Cannot import dependency reference", e.Error())
			return
		}
		ref, e := one(arr(obj(data)["references"]), "inputName", parts[2])
		if e != nil {
			invalid()
			return
		}
		fields[constants.AttrID] = ref[constants.AttrID]
		fields[constants.AttrStackDependencyID] = obj(data)[constants.AttrID]
		fields[constants.AttrInputName] = parts[2]
	case "run", "version":
		r.Diagnostics.AddError("Import unavailable", "Upstream has no importer for this type.")
		return
	case "environment_variable",
		"mounted_file",
		"webhook",
		"drift_detection",
		"aws_role",
		"stack_aws_role",
		"gcp_service_account",
		"stack_gcp_service_account":
		if len(parts) < 2 ||
			(parts[0] != "stack" && parts[0] != "module" && parts[0] != "context") {
			invalid()
			return
		}
		fields[parts[0]+"_id"] = parts[1]
		if key := map[string]string{"environment_variable": constants.AttrName, "mounted_file": constants.AttrRelativePath, "webhook": constants.AttrID}[b.Type]; key != "" {
			if len(parts) != 3 {
				invalid()
				return
			}
			fields[key] = parts[2]
		}
	case "scheduled_run",
		"scheduled_task",
		"scheduled_delete_stack",
		"template_deployment",
		"context_attachment",
		"policy_attachment",
		"aws_integration_attachment",
		"azure_integration_attachment",
		"stack_dependency":
		if len(parts) != 2 {
			invalid()
			return
		}
		setPairIdentity(b.Type, parts, fields)
	case "stack_destructor", "stack_activator":
		fields[constants.AttrStackID] = q.ID
	case "worker_pool_recycle":
		fields[constants.AttrWorkerPoolID] = strings.TrimPrefix(
			q.ID,
			constants.WorkerPoolRecyclePrefix,
		)
	case "azure_integration_consent":
		fields[constants.AttrIntegrationID] = q.ID
	}
	for k, v := range fields {
		r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root(k), v)...)
	}
}

// setPairIdentity expands a validated two-part import ID.
func setPairIdentity(kind string, parts []string, fields object) {
	switch kind {
	case "template_deployment":
		fields[constants.AttrTemplateID] = parts[0]
		fields[constants.AttrID] = parts[1]
	case "stack_dependency":
		fields[constants.AttrStackID] = parts[0]
		fields[constants.AttrDependsOnStackID] = parts[1]
	case "context_attachment",
		"policy_attachment",
		"aws_integration_attachment",
		"azure_integration_attachment":
		key := map[string]string{"context_attachment": constants.AttrContextID, "policy_attachment": constants.AttrPolicyID}[kind]
		if key == "" {
			key = constants.AttrIntegrationID
		}
		fields[key] = parts[0]
		fields[constants.AttrStackID] = parts[1]
	default:
		fields[constants.AttrStackID] = parts[0]
		fields[constants.AttrScheduleID] = parts[1]
	}
}

// importRoleBinding resolves the subject omitted from a legacy role binding ID.
func (c Client) importRoleBinding(
	ctx context.Context,
	parts []string,
	fields object,
	r *resource.ImportStateResponse,
	invalid func(),
) bool {
	if len(parts) != 2 {
		invalid()
		return false
	}
	field := map[string]string{"API": constants.AttrAPIKeyID, "IDP": constants.AttrIDPGroupMappingID, "USER": constants.AttrUserID, "STACK": constants.AttrStackID, "FLOWS": constants.AttrFlowsProjectID}[parts[0]]
	if field == "" {
		invalid()
		return false
	}
	prefix, _, e := roleBinding(object{field: "subject"})
	id, err := segment(parts[1])
	if e != nil || err != nil {
		invalid()
		return false
	}
	data, e := c.call(ctx, http.MethodGet, prefix+"/"+id, nil)
	if e != nil {
		r.Diagnostics.AddError("Cannot import role binding", e.Error())
		return false
	}
	key := map[string]string{"API": "apiKey", "IDP": "userGroup", "USER": "user", "STACK": "stack", "FLOWS": "flowsProject"}[parts[0]]
	subject := first(obj(data), key+"ID", key+"Id")
	if subject == "" {
		subject = str(obj(obj(data)[key])[constants.AttrID])
	}
	if subject == "" {
		invalid()
		return false
	}
	fields[field] = subject
	fields[constants.AttrID] = parts[1]
	return true
}
