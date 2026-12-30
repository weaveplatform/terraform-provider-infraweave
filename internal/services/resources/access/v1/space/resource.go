package restV1Space

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	f "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

// ResourceName identifies this resource in lifecycle logs and diagnostics.
const ResourceName = constants.ProviderTypePrefix + constants.ServiceSpace

type SpaceResource struct {
	client           *sdk.Client
	ReadPermissions  []string
	WritePermissions map[string][]string
}

// NewSpaceResource returns a new infraweave_space resource.
func NewSpaceResource() f.Resource {
	return &SpaceResource{
		ReadPermissions: []string{"SPACE_READ"},
		WritePermissions: map[string][]string{
			constants.TfOperationCreate: {"SPACE_ADMIN"},
			constants.TfOperationUpdate: {"SPACE_ADMIN"},
			constants.TfOperationDelete: {"SPACE_ADMIN"},
		},
	}
}

// Metadata returns the Terraform type name for the resource.
func (s *SpaceResource) Metadata(_ context.Context, q f.MetadataRequest, r *f.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + constants.ServiceSpace
}

// Schema defines the schema for the infraweave_space resource.
func (s *SpaceResource) Schema(_ context.Context, _ f.SchemaRequest, r *f.SchemaResponse) {
	r.Schema = Schema()
}

// Configure sets the Infraweave client for the resource.
func (s *SpaceResource) Configure(_ context.Context, q f.ConfigureRequest, r *f.ConfigureResponse) {
	if q.ProviderData != nil {
		s.client = q.ProviderData.(*sdk.Client)
	}
}

// ImportState seeds the space ID for the first refresh.
func (r *SpaceResource) ImportState(
	ctx context.Context,
	req f.ImportStateRequest,
	resp *f.ImportStateResponse,
) {
	ctx = tflog.SetField(ctx, constants.LogFieldTypeName, ResourceName)
	ctx = tflog.SetField(ctx, constants.LogFieldKind, constants.LogKindResource)
	ctx = tflog.SetField(ctx, constants.LogFieldOperation, constants.TfOperationImportState)
	tflog.Debug(ctx, fmt.Sprintf("Starting ImportState method for: %s", ResourceName))
	f.ImportStatePassthroughWithIdentity(
		ctx,
		path.Root(constants.AttrID),
		path.Root(constants.AttrID),
		req,
		resp,
	)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, fmt.Sprintf("Finished ImportState Method: %s", ResourceName))
}

// IdentitySchema defines the identity used by list queries and identity imports.
func (s *SpaceResource) IdentitySchema(
	_ context.Context,
	_ f.IdentitySchemaRequest,
	r *f.IdentitySchemaResponse,
) {
	r.IdentitySchema = identityschema.Schema{Attributes: map[string]identityschema.Attribute{
		constants.AttrID: identityschema.StringAttribute{RequiredForImport: true},
	}}
}
