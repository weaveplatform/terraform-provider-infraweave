package constants

// Environment variable names supported by the provider and current-context lookups.
const (
	EnvAPIEndpoint       = "INFRAWEAVE_API_KEY_ENDPOINT" // #nosec G101 -- environment variable name only
	EnvAPIKeyID          = "INFRAWEAVE_API_KEY_ID"       // #nosec G101 -- environment variable name only
	EnvAPIKeySecret      = "INFRAWEAVE_API_KEY_SECRET"   // #nosec G101 -- environment variable name only
	EnvAPIToken          = "INFRAWEAVE_API_TOKEN"        // #nosec G101 -- environment variable name only
	EnvCTLEndpoint       = "INFRAWEAVECTL_ENDPOINT"
	EnvCTLToken          = "INFRAWEAVECTL_TOKEN"          // #nosec G101 -- environment variable name only
	EnvCTLAPIKey         = "INFRAWEAVECTL_API_KEY"        // #nosec G101 -- environment variable name only
	EnvCTLAPIKeySecret   = "INFRAWEAVECTL_API_KEY_SECRET" // #nosec G101 -- environment variable name only
	EnvTerraformEndpoint = "TF_VAR_infraweave_api_endpoint"
	EnvTerraformStackID  = "TF_VAR_infraweave_stack_id"
	EnvTerraformSpaceID  = "TF_VAR_infraweave_space_id"
)
