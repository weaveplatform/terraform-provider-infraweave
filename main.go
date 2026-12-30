package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/weaveplatform/terraform-provider-infraweave/internal/constants"
	"github.com/weaveplatform/terraform-provider-infraweave/internal/provider"
)

var version = "dev"

// main serves the Infraweave provider over Terraform plugin protocol 6.
func main() {
	if err := providerserver.Serve(
		context.Background(),
		provider.NewInfraweaveProvider(version),
		providerserver.ServeOpts{
			Address:         constants.ProviderAddress,
			ProtocolVersion: constants.ProtocolVersion,
		},
	); err != nil {
		log.Fatal(err)
	}
}
