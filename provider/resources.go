// Package bivrotha maps the Terraform provider (sdk/terraform) into a Pulumi package with the
// pulumi-terraform-bridge (plugin-framework flavour). Every bivrotha_* resource becomes bivrotha:index:<Name>.
package bivrotha

import (
	_ "embed"

	"github.com/bivrotha-dev/terraform-provider-bivrotha/shim"
	pf "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"
)

// Version is set at build time with -ldflags "-X github.com/bivrotha-dev/bivrotha-pulumi/provider.Version=...".
var Version = "0.0.1-dev"

//go:embed cmd/pulumi-resource-bivrotha/bridge-metadata.json
var metadata []byte

func Provider() tfbridge.ProviderInfo {
	p := tfbridge.ProviderInfo{
		P:                 pf.ShimProvider(shim.New(Version)()),
		Name:              "bivrotha",
		DisplayName:       "Bivrotha",
		Publisher:         "Bivrotha",
		LogoURL:           "",
		PluginDownloadURL: "github://api.github.com/bivrotha-dev/bivrotha-pulumi",
		Description:       "Manage Bivrotha properties, flags, audiences, destinations, consent and more as code.",
		Keywords:          []string{"bivrotha", "cdp", "consent", "category/utility"},
		License:           "Apache-2.0",
		Homepage:          "https://bivrotha.com",
		Repository:        "https://github.com/bivrotha-dev/bivrotha-pulumi",
		GitHubOrg:         "bivrotha-dev",
		Version:           Version,
		MetadataInfo:      tfbridge.NewProviderMetadata(metadata),
		Config: map[string]*tfbridge.SchemaInfo{
			"token":               {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_TOKEN", "BIVROTHA_API_TOKEN", "NET_API_TOKEN"}}, Secret: tfbridge.True()},
			"base_url":            {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_API_URL", "NET_API_URL"}}},
			"org":                 {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_ORG", "NET_ORG"}}},
			"confirm_environment": {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_CONFIRM_ENV"}}},
			// approved config approval id, sent as x-config-approval (CFG-8); config_approval is an alias
			"approval_id":     {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_CONFIG_APPROVAL"}}},
			"config_approval": {},
			// DX-71: the provider registers what it manages in /config/state; the lock follows lock (default
			// true) and the rows are labelled with the tool, which is pulumi here
			"lock":   {Default: &tfbridge.DefaultInfo{EnvVars: []string{"BIVROTHA_LOCK"}}},
			"source": {
				Default: &tfbridge.DefaultInfo{Value: "pulumi", EnvVars: []string{"BIVROTHA_SOURCE"}},
				Doc:     "Label recorded for the resources in /config/state and shown as \"managed by\"; the part before ':' names the tool (terraform or pulumi). Default pulumi. Env: BIVROTHA_SOURCE.",
			},
		},
		JavaScript: &tfbridge.JavaScriptInfo{PackageName: "@bivrotha/pulumi", RespectSchemaVersion: true},
		Python:     &tfbridge.PythonInfo{PackageName: "pulumi_bivrotha", RespectSchemaVersion: true},
		Golang: &tfbridge.GolangInfo{
			ImportBasePath:                 "github.com/bivrotha-dev/bivrotha-pulumi/sdk/go/bivrotha",
			GenerateResourceContainerTypes: true,
			RespectSchemaVersion:           true,
		},
		CSharp: &tfbridge.CSharpInfo{RootNamespace: "Bivrotha.Pulumi", RespectSchemaVersion: true},
	}
	// bivrotha_flag -> bivrotha:index:Flag, and so on for every resource and data source.
	p.MustComputeTokens(tokens.SingleModule("bivrotha_", "index", tokens.MakeStandard("bivrotha")))
	p.MustApplyAutoAliases()
	p.SetAutonaming(255, "-")
	return p
}
