package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/ohdearapp/terraform-provider-ohdear/internal"
	"github.com/ohdearapp/terraform-provider-ohdear/internal/provider"
)

// Format example Terraform files
//go:generate terraform fmt -recursive ./examples/

// Run the docs generation tool
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name terraform-provider-ohdear

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(internal.Version), providerserver.ServeOpts{
		Address: "registry.terraform.io/ohdearapp/ohdear",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
