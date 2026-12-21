// Package constants groups provider-wide names and lifecycle defaults.
package constants

// Provider registration and Terraform type naming.
const (
	ProviderName       = "infraweave"
	ProviderNamespace  = "weaveplatform"
	ProviderAddress    = "registry.terraform.io/" + ProviderNamespace + "/" + ProviderName
	ProviderTypePrefix = ProviderName + "_"
	ProtocolVersion    = 6
)
