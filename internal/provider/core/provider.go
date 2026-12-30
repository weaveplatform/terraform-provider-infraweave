package core

import (
	"context"
	"net/url"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/weaveplatform/infraweave/pkg/sdk"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
)

var _ provider.ProviderWithListResources = &InfraweaveProvider{}

// ListResources returns the discovery constructors registered for this provider.
func (p *InfraweaveProvider) ListResources(context.Context) []func() list.ListResource {
	return p.Registry.ListResources
}

type Registry struct {
	ListResources []func() list.ListResource
	Resources     []func() resource.Resource
	DataSources   []func() datasource.DataSource
}
type InfraweaveProvider struct {
	Version  string
	Registry Registry
}

// Metadata reports the provider name and build version.
func (p *InfraweaveProvider) Metadata(
	_ context.Context,
	_ provider.MetadataRequest,
	r *provider.MetadataResponse,
) {
	r.TypeName = constants.ProviderName
	r.Version = p.Version
}

// Resources returns the resource constructors registered for this provider instance.
func (p *InfraweaveProvider) Resources(context.Context) []func() resource.Resource {
	return p.Registry.Resources
}

// DataSources returns the data source constructors registered for this provider instance.
func (p *InfraweaveProvider) DataSources(context.Context) []func() datasource.DataSource {
	return p.Registry.DataSources
}

// Schema defines the endpoint and credential attributes for the provider.
func (p *InfraweaveProvider) Schema(
	_ context.Context,
	_ provider.SchemaRequest,
	r *provider.SchemaResponse,
) {
	r.Schema.Attributes = map[string]schema.Attribute{}
	for _, k := range []string{"api_key_endpoint", "api_key_id", "api_key_secret", "api_token"} {
		r.Schema.Attributes[k] = schema.StringAttribute{
			Optional:  true,
			Sensitive: k == "api_key_secret" || k == "api_token",
		}
	}
}

// Configure resolves configuration and environment variables, validates the endpoint and credentials, and shares one SDK client with both registries.
func (p *InfraweaveProvider) Configure(
	ctx context.Context,
	q provider.ConfigureRequest,
	r *provider.ConfigureResponse,
) {
	var cfg struct {
		Endpoint types.String `tfsdk:"api_key_endpoint"`
		ID       types.String `tfsdk:"api_key_id"`
		Secret   types.String `tfsdk:"api_key_secret"`
		Token    types.String `tfsdk:"api_token"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &cfg)...)
	if r.Diagnostics.HasError() {
		return
	}
	resolve := func(v types.String, keys ...string) string {
		if v.IsUnknown() {
			r.Diagnostics.AddError("Unknown provider configuration", keys[0]+" must be known")
			return ""
		}
		if !v.IsNull() {
			return v.ValueString()
		}
		for _, key := range keys {
			if val := os.Getenv(key); val != "" {
				return val
			}
		}
		return ""
	}
	base := resolve(
		cfg.Endpoint,
		constants.EnvAPIEndpoint,
		constants.EnvTerraformEndpoint,
		constants.EnvCTLEndpoint,
	)
	u, e := url.Parse(strings.TrimSuffix(strings.TrimSuffix(base, "/"), sdk.APIPrefix))
	if e != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" ||
		u.Fragment != "" ||
		(u.Scheme != "https" && u.Scheme != "http") {
		r.Diagnostics.AddError(
			"Invalid API endpoint",
			"Provide an HTTP or HTTPS origin, optionally ending in /api/v1.",
		)
		return
	}
	token := resolve(cfg.Token, constants.EnvAPIToken, constants.EnvCTLToken)
	id := resolve(cfg.ID, constants.EnvAPIKeyID, constants.EnvCTLAPIKey)
	secret := resolve(cfg.Secret, constants.EnvAPIKeySecret, constants.EnvCTLAPIKeySecret)
	if r.Diagnostics.HasError() {
		return
	}
	opt := sdk.WithToken(token)
	if token == "" && id != "" && secret != "" {
		opt = sdk.WithAPIKey(id, secret)
	} else if token == "" || id != "" || secret != "" {
		r.Diagnostics.AddError("Invalid credentials", "Supply one token or a key ID and secret.")
		return
	}
	c, e := sdk.New(u.String(), opt)
	if e != nil {
		r.Diagnostics.AddError("Client initialization failed", e.Error())
		return
	}
	r.ResourceData = c
	r.ListResourceData = c
	r.DataSourceData = c
}
