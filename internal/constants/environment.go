package constants

// Environment variable names supported by the provider and current-context lookups.
const (
	EnvAPIEndpoint       = "INFRAWEAVE_API_KEY_ENDPOINT"
	EnvAPIKeyID          = "INFRAWEAVE_API_KEY_ID"
	EnvAPIKeySecret      = "INFRAWEAVE_API_KEY_SECRET"
	EnvAPIToken          = "INFRAWEAVE_API_TOKEN"
	EnvCTLEndpoint       = "INFRAWEAVECTL_ENDPOINT"
	EnvCTLToken          = "INFRAWEAVECTL_TOKEN"
	EnvCTLAPIKey         = "INFRAWEAVECTL_API_KEY"
	EnvCTLAPIKeySecret   = "INFRAWEAVECTL_API_KEY_SECRET"
	EnvTerraformEndpoint = "TF_VAR_infraweave_api_endpoint"
	EnvTerraformStackID  = "TF_VAR_infraweave_stack_id"
	EnvTerraformSpaceID  = "TF_VAR_infraweave_space_id"
)
