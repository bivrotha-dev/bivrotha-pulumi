// The Pulumi resource plugin: serves the bridged provider over gRPC.
package main

import (
	"context"
	_ "embed"

	pf "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"

	bivrotha "github.com/bivrotha-dev/bivrotha-pulumi/provider"
)

//go:embed schema.json
var schema []byte

func main() {
	meta := pf.ProviderMetadata{PackageSchema: schema}
	pf.Main(context.Background(), "bivrotha", bivrotha.Provider(), meta)
}
