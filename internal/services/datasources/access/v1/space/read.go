package restV1Space

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/logging"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/resolvers"
)

// Read handles the Read operation for the infraweave_space data source.
//
// Operation: Resolve the configured lookup and populate the data source.
// API Calls:
//   - GET /api/v1/spaces/{spaceId}
//   - GET /api/v1/spaces (when resolving the top space)
//
// Reference: https://github.com/weaveplatform/infraweave/blob/4afb6844b4c9/api/api.openapi.yaml#L17653
func (s *SpaceDataSource) Read(
	ctx context.Context,
	q datasource.ReadRequest,
	r *datasource.ReadResponse,
) {
	log := logging.Start(
		ctx,
		constants.LogKindDataSource,
		constants.ServiceSpace,
		constants.TfOperationRead,
	)
	defer log.Finish(&r.Diagnostics)
	var m SpaceDataSourceModel
	r.Diagnostics.Append(q.Config.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	id, e := resolvers.Parent(ctx, s.client, m.SpaceId.ValueString())
	if e != nil {
		r.Diagnostics.AddError("Space lookup failed", e.Error())
		return
	}
	res, e := s.client.API.SpaceWithResponse(ctx, id)
	if e == nil {
		e = sdk.Check(res.HTTPResponse, res.Body)
	}
	if e != nil {
		r.Diagnostics.AddError("Space read failed", e.Error())
		return
	}
	v := res.JSON200
	if v == nil || v.Id == "" {
		r.Diagnostics.AddError("Invalid space response", "Expected a space ID.")
		return
	}
	m = MapRemoteStateToTerraform(ctx, m, v, &r.Diagnostics)
	log.Target(m.Id)
	if !r.Diagnostics.HasError() {
		r.Diagnostics.Append(r.State.Set(ctx, &m)...)
	}
}
