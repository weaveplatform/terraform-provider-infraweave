package restV1Space

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/logging"
)

// MapRemoteStateToTerraform maps the REST space response to Terraform state.
func MapRemoteStateToTerraform(
	ctx context.Context,
	data SpaceDataSourceModel,
	remote *api.Space,
	d *diag.Diagnostics,
) SpaceDataSourceModel {
	if remote == nil {
		logging.SkipState(ctx, constants.LogKindDataSource, constants.ServiceSpace)
		return data
	}
	log := logging.Start(
		ctx,
		constants.LogKindDataSource,
		constants.ServiceSpace,
		constants.LogActionMapState,
	)
	defer log.Finish(d)
	data.Id = convert.RESTToFrameworkString(&remote.Id)
	log.Target(data.Id)
	data.Name = convert.RESTToFrameworkString(&remote.Name)
	data.Description = convert.RESTToFrameworkString(&remote.Description)
	data.ParentSpaceId = convert.RESTToFrameworkString(remote.ParentSpace)
	data.InheritEntities = convert.RESTToFrameworkBool(&remote.InheritEntities)
	data.Labels = convert.RESTToFrameworkStringSet(ctx, remote.Labels, d)
	return data
}
