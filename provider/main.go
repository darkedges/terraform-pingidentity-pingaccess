package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	pingaccess "pingaccess-emulator/provider/internal/provider"
)

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with debugger support")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/local/pingaccess",
		Debug:   debug,
	}
	if err := providerserver.Serve(context.Background(), pingaccess.New(version), opts); err != nil {
		log.Fatal(err)
	}
}
