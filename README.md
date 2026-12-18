# Bivrotha Pulumi provider

Manage Bivrotha as code with Pulumi. The package is generated from the Terraform provider with pulumi-terraform-bridge, so the two cover the same resources.

This repository is a read-only mirror of the package in the Bivrotha monorepo. Open issues here; changes land upstream and sync automatically.

```ts
import * as bivrotha from "@bivrotha/pulumi";

const flag = new bivrotha.Flag("checkout", {
  propertyId: "…",
  key: "checkout_v2",
  enabled: true,
  defaultVariant: "control",
});
```

Configuration: `bivrotha:baseUrl`, `bivrotha:org`, `bivrotha:token` (secret), or the env vars `BIVROTHA_API_URL`, `BIVROTHA_ORG`, `BIVROTHA_API_TOKEN`.
`bivrotha:configApproval` (env `BIVROTHA_CONFIG_APPROVAL`) is sent as `x-config-approval`: the id of an approved config request, needed for sensitive kinds when the org requires four eyes. `bivrotha:confirmEnvironment` (env `BIVROTHA_CONFIRM_ENV`) is sent as `x-confirm-environment`.

## Build

```sh
make tfgen        # go mod tidy + provider/cmd/pulumi-resource-bivrotha/schema.json
make provider     # bin/pulumi-resource-bivrotha
make build_sdks   # sdk/{nodejs,python,go,dotnet}
```

CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) runs these on every push. Tags `v*` publish the plugin binaries to GitHub releases and, when the repository variables are set, the language SDKs to npm (`NPM_TOKEN`), PyPI (`PYPI_API_TOKEN`) and NuGet (`NUGET_API_KEY`).
