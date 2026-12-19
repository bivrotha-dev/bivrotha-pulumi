// Generates schema.json and the language SDKs from the Terraform provider.
package main

import (
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfgen"

	bivrotha "github.com/bivrotha-dev/bivrotha-pulumi/provider"
)

func main() { tfgen.Main("bivrotha", bivrotha.Provider()) }
