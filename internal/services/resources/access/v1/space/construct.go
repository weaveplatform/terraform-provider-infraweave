package restV1Space

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/infraweave/pkg/client/api"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/constructors"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/convert"
	resterrors "github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/errors/rest"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/logging"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/services/common/resolvers"
)

// constructResource converts the space model to api.SpaceInput and resolves its parent slug.
func (s *SpaceResource) constructResource(
	ctx context.Context,
	m SpaceResourceModel,
	operation string,
	d *diag.Diagnostics,
) api.SpaceInput {
	log := logging.Start(
		ctx,
		constants.LogKindResource,
		constants.ServiceSpace,
		constants.LogActionConstruct,
	)
	defer log.Finish(d)
	log.Target(m.ID)
	labels := convert.FrameworkToRESTStringSet(ctx, m.Labels, d)
	if d.HasError() {
		return api.SpaceInput{}
	}
	parent, e := resolvers.Parent(ctx, s.client, m.ParentSpaceId.ValueString())
	if e != nil {
		resterrors.Report(ctx, e, d, operation, s.ReadPermissions)
		return api.SpaceInput{}
	}
	requestBody := api.SpaceInput{
		Name:            m.Name.ValueString(),
		ParentSpace:     parent,
		Description:     m.Description.ValueString(),
		InheritEntities: m.InheritEntities.ValueBool(),
		Labels:          labels,
	}

	if err := constructors.DebugLogRESTObject(
		ctx,
		fmt.Sprintf(
			"Final JSON to be sent to Infraweave REST API for resource %s",
			constants.ProviderTypePrefix+constants.ServiceSpace,
		),
		requestBody,
	); err != nil {
		tflog.Error(
			ctx,
			"Failed to debug log object",
			map[string]any{constants.LogFieldError: err.Error()},
		)
	}
	return requestBody
}
