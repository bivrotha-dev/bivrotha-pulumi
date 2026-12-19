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

// lookalikes (docs/lookalikes.md): k is rejected below 50, never clamped
new bivrotha.LookalikeConfig("lookalikes", { k: 200, horizonDays: 30, networkOptIn: false });
new bivrotha.LookalikeSeed("vips", { name: "vips", source: "segment", ref: "<audience id>" });

// aspect overrides (docs/aspects.md): unset fields keep the standard value
new bivrotha.AspectOverride("age-band", { key: "demographics.age_band", label: "Age group" });
```

Configuration: `bivrotha:baseUrl`, `bivrotha:org`, `bivrotha:token` (secret), `bivrotha:approvalId`, or the env vars `BIVROTHA_API_URL`, `BIVROTHA_ORG`,
`BIVROTHA_TOKEN` (`BIVROTHA_API_TOKEN` and `NET_*` still work) and `BIVROTHA_CONFIG_APPROVAL`.
`bivrotha:configApproval` is an alias of `bivrotha:approvalId`. `bivrotha:confirmEnvironment` (env `BIVROTHA_CONFIRM_ENV`) is sent as `x-confirm-environment`.

## Build

```sh
make tfgen        # go mod tidy + provider/cmd/pulumi-resource-bivrotha/schema.json
make provider     # bin/pulumi-resource-bivrotha
make build_sdks   # sdk/{nodejs,python,go,dotnet}
```

CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) runs these on every push. Tags `v*` publish the plugin binaries to GitHub releases and, when the repository variables are set, the language SDKs to npm (`NPM_TOKEN`), PyPI (`PYPI_API_TOKEN`) and NuGet (`NUGET_API_KEY`).
