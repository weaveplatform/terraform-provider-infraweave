package restV1Space

import (
	"context"

	f "github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

type SpaceDataSource struct{ client *sdk.Client }

// NewSpaceDataSource returns a new infraweave_space data source.
func NewSpaceDataSource() f.DataSource { return &SpaceDataSource{} }

// Metadata returns the Terraform type name for the data source.
func (s *SpaceDataSource) Metadata(_ context.Context, q f.MetadataRequest, r *f.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + constants.ServiceSpace
}

// Schema defines the schema for the infraweave_space data source.
func (s *SpaceDataSource) Schema(_ context.Context, _ f.SchemaRequest, r *f.SchemaResponse) {
	r.Schema = Schema()
}

// Configure sets the Infraweave client for the data source.
func (s *SpaceDataSource) Configure(
	_ context.Context,
	q f.ConfigureRequest,
	r *f.ConfigureResponse,
) {
	if q.ProviderData != nil {
		s.client = q.ProviderData.(*sdk.Client)
	}
}
