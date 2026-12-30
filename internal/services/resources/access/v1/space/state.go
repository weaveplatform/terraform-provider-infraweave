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
	data SpaceResourceModel,
	remote *api.Space,
	parent string,
	d *diag.Diagnostics,
) SpaceResourceModel {
	if remote == nil {
		logging.SkipState(ctx, constants.LogKindResource, constants.ServiceSpace)
		return data
	}
	log := logging.Start(
		ctx,
		constants.LogKindResource,
		constants.ServiceSpace,
		constants.LogActionMapState,
	)
	defer log.Finish(d)
	data.ID = convert.RESTToFrameworkString(&remote.Id)
	log.Target(data.ID)
	data.Name = convert.RESTToFrameworkString(&remote.Name)
	if !data.Description.IsNull() || remote.Description != "" {
		data.Description = convert.RESTToFrameworkString(&remote.Description)
	}
	if !data.InheritEntities.IsNull() || remote.InheritEntities {
		data.InheritEntities = convert.RESTToFrameworkBool(&remote.InheritEntities)
	}
	if !data.Labels.IsNull() || len(remote.Labels) > 0 {
		data.Labels = convert.RESTToFrameworkStringSet(ctx, append([]string{}, remote.Labels...), d)
	}
	// Keep the configured root alias while the API returns the account slug.
	if remote.ParentSpace == nil || parent != *remote.ParentSpace {
		data.ParentSpaceId = convert.RESTToFrameworkString(remote.ParentSpace)
	}
	return data
}
