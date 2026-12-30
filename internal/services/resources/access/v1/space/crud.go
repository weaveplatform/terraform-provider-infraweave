package restV1Space

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/crud"
	errors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/resolvers"
	sharedmodels "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/shared_models/v1"
)

// Create handles the Create operation for the infraweave_space resource.
//
// Operation: Apply the planned configuration and record the resulting identity.
// API Calls:
//   - POST /api/v1/spaces
//   - GET /api/v1/spaces/{spaceId} (read with retry)
//   - GET /api/v1/spaces (when resolving the top space)
//
// Reference: https://github.com/weaveplatform/infraweave/blob/4afb6844b4c9/api/api.openapi.yaml#L17444
func (r *SpaceResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var object SpaceResourceModel

	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, ResourceName)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, constants.LogKindResource)
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, constants.TfOperationCreate)
	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, nil, constants.DefaultCreateTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	requestBody := r.constructResource(ctx, object, constants.TfOperationCreate, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	createdResource, err := r.client.API.SpaceCreateWithResponse(ctx, nil, requestBody)
	if err == nil {
		err = sdk.Check(createdResource.HTTPResponse, createdResource.Body)
	}
	if err != nil {
		errors.HandleRESTError(
			ctx,
			err,
			resp,
			constants.TfOperationCreate,
			r.WritePermissions[constants.TfOperationCreate],
		)
		return
	}

	if createdResource.JSON201 == nil || createdResource.JSON201.Id == "" {
		resp.Diagnostics.AddError("Invalid create response", "Expected a space ID.")
		return
	}
	object.ID = types.StringValue(createdResource.JSON201.Id)

	ctx = tflog.SetField(ctx, constants.LogFieldID, object.ID.ValueString())
	tflog.Debug(
		ctx,
		fmt.Sprintf("Successfully created %s with ID: %s", ResourceName, object.ID.ValueString()),
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(
		crud.SetIdentity(
			ctx,
			resp.Identity,
			map[string]any{constants.AttrID: object.ID.ValueString()},
		)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{
		State:        resp.State,
		ProviderMeta: req.ProviderMeta,
		Identity:     resp.Identity,
	}
	resp.Diagnostics.Append(crud.SetPartialState(&resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationCreate
	opts.ResourceTypeName = ResourceName
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(req.Plan)

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after create",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Create Method: %s", ResourceName))
}

// Read handles the Read operation for the infraweave_space resource.
//
// Operation: Refresh Terraform state and remove the instance if it no longer exists.
// API Calls:
//   - GET /api/v1/spaces/{spaceId}
//   - GET /api/v1/spaces (when resolving the top space)
//
// Reference: https://github.com/weaveplatform/infraweave/blob/4afb6844b4c9/api/api.openapi.yaml#L17653
func (r *SpaceResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var object SpaceResourceModel
	var identity sharedmodels.ResourceIdentity

	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, ResourceName)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, constants.LogKindResource)
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, constants.TfOperationRead)
	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for: %s", ResourceName))

	operation := constants.TfOperationRead
	if retryOp, ok := crud.RetryOperation(ctx); ok {
		operation = retryOp
	}
	ctx = tflog.SetField(ctx, constants.LogFieldInitiatingOperation, operation)

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = tflog.SetField(ctx, constants.LogFieldID, object.ID.ValueString())
	tflog.Debug(ctx, fmt.Sprintf("Reading %s with ID: %s", ResourceName, object.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, nil, constants.DefaultReadTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	identity.ID = object.ID.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	response, err := r.client.API.SpaceWithResponse(ctx, object.ID.ValueString())
	if err == nil {
		err = sdk.Check(response.HTTPResponse, response.Body)
		if response.HTTPResponse.StatusCode == http.StatusAccepted {
			err = &sdk.HTTPError{Status: http.StatusAccepted}
		}
	}
	if err != nil {
		errors.HandleRESTError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	remoteResource := response.JSON200
	if remoteResource == nil || remoteResource.Id != object.ID.ValueString() {
		resp.Diagnostics.AddError("Invalid space response", "Expected matching ID.")
		return
	}
	parent, err := resolvers.Parent(ctx, r.client, object.ParentSpaceId.ValueString())
	if err != nil {
		errors.HandleRESTError(ctx, errors.Dependency(err), resp, operation, r.ReadPermissions)
		return
	}
	object = MapRemoteStateToTerraform(ctx, object, remoteResource, parent, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for the infraweave_space resource.
//
// Operation: Apply the planned changes and retain the resource identity.
// API Calls:
//   - PUT /api/v1/spaces/{spaceId}
//   - GET /api/v1/spaces/{spaceId} (read with retry)
//   - GET /api/v1/spaces (when resolving the top space)
//
// Reference: https://github.com/weaveplatform/infraweave/blob/4afb6844b4c9/api/api.openapi.yaml#L17766
func (r *SpaceResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan SpaceResourceModel
	var state SpaceResourceModel

	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, ResourceName)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, constants.LogKindResource)
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, constants.TfOperationUpdate)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx = tflog.SetField(ctx, constants.LogFieldID, state.ID.ValueString())
	tflog.Debug(ctx, fmt.Sprintf("Updating %s with ID: %s", ResourceName, state.ID.ValueString()))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, nil, constants.DefaultUpdateTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	plan.ID = state.ID
	requestBody := r.constructResource(ctx, plan, constants.TfOperationUpdate, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updatedResource, err := r.client.API.SpaceUpdateWithResponse(
		ctx,
		state.ID.ValueString(),
		nil,
		requestBody,
	)
	if err == nil {
		err = sdk.Check(updatedResource.HTTPResponse, updatedResource.Body)
	}
	if err != nil {
		errors.HandleRESTError(
			ctx,
			err,
			resp,
			constants.TfOperationUpdate,
			r.WritePermissions[constants.TfOperationUpdate],
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(
		crud.SetIdentity(
			ctx,
			resp.Identity,
			map[string]any{constants.AttrID: plan.ID.ValueString()},
		)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{
		State:        resp.State,
		ProviderMeta: req.ProviderMeta,
		Identity:     resp.Identity,
	}
	resp.Diagnostics.Append(crud.SetPartialState(&resp.State)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}

	opts := crud.DefaultReadWithRetryOptions()
	opts.Operation = constants.TfOperationUpdate
	opts.ResourceTypeName = ResourceName
	opts.ConsistencyPredicate = crud.AttributesMatchPredicate(req.Plan)

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, opts)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(
		ctx,
		fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, state.ID.ValueString()),
	)
}

// Delete handles the Delete operation for the infraweave_space resource.
//
// Operation: Remove the remote object identified by Terraform state.
// API Calls:
//   - DELETE /api/v1/spaces/{spaceId}
//
// Reference: https://github.com/weaveplatform/infraweave/blob/4afb6844b4c9/api/api.openapi.yaml#L17601
func (r *SpaceResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var object SpaceResourceModel

	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, ResourceName)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, constants.LogKindResource)
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, constants.TfOperationDelete)
	tflog.Debug(ctx, fmt.Sprintf("Starting deletion of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, nil, constants.DefaultDeleteTimeout, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	resourceID := object.ID.ValueString()
	ctx = tflog.SetField(ctx, constants.LogFieldID, resourceID)
	tflog.Info(ctx, fmt.Sprintf("Deleting %s with ID: %s", ResourceName, resourceID))

	response, err := r.client.API.SpaceDeleteWithResponse(ctx, resourceID, nil)
	if err == nil {
		err = sdk.Check(response.HTTPResponse, response.Body)
	}
	if err != nil {
		errors.HandleRESTError(
			ctx,
			err,
			resp,
			constants.TfOperationDelete,
			r.WritePermissions[constants.TfOperationDelete],
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Deleted %s with ID: %s", ResourceName, resourceID))
	tflog.Debug(ctx, fmt.Sprintf("Removing %s from Terraform state", ResourceName))
	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}
