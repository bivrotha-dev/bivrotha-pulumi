# Bivrotha Pulumi provider

Manage Bivrotha as code with Pulumi. The package is generated from the Terraform provider with pulumi-terraform-bridge, so the two cover the same resources. Which `bivrotha apply` YAML kind each resource matches is in [config coverage](https://bivrotha.com/docs/reference/config-coverage).

<!-- facts:terraform-coverage:pulumi:start -->
Resources (46): `bivrotha.AlertChannel`, `bivrotha.ApiKey`, `bivrotha.AspectOverride`, `bivrotha.Audience`, `bivrotha.Catalog`, `bivrotha.CatalogFeed`, `bivrotha.CatalogTriggers`, `bivrotha.ComputedTrait`, `bivrotha.ConnectorInbound`, `bivrotha.ConnectorSource`, `bivrotha.ConsentRegionGroup`, `bivrotha.ConsentSettings`, `bivrotha.CustomAspect`, `bivrotha.Dashboard`, `bivrotha.Destination`, `bivrotha.EventPolicy`, `bivrotha.Experiment`, `bivrotha.Flag`, `bivrotha.Handoff`, `bivrotha.Hostname`, `bivrotha.IdentityRules`, `bivrotha.InterestAlias`, `bivrotha.Journey`, `bivrotha.JourneySettings`, `bivrotha.LookalikeConfig`, `bivrotha.LookalikeSeed`, `bivrotha.Member`, `bivrotha.MemberPolicy`, `bivrotha.Milestones`, `bivrotha.Prediction`, `bivrotha.PreferenceCentre`, `bivrotha.PreferenceDefinition`, `bivrotha.Property`, `bivrotha.RecommendationSlot`, `bivrotha.Report`, `bivrotha.RetentionPolicy`, `bivrotha.Role`, `bivrotha.Schema`, `bivrotha.SchemaSettings`, `bivrotha.SdkConfig`, `bivrotha.Source`, `bivrotha.Transformation`, `bivrotha.WarehouseConnection`, `bivrotha.WarehouseExport`, `bivrotha.WarehouseModel`, `bivrotha.Webhook`.

Functions (12): `bivrotha.getAudiences`, `bivrotha.getCatalogOwners`, `bivrotha.getCatalogs`, `bivrotha.getComputedTraits`, `bivrotha.getConsentPurposes`, `bivrotha.getDestinations`, `bivrotha.getProperties`, `bivrotha.getProperty`, `bivrotha.getRecommendationSlots`, `bivrotha.getSchema`, `bivrotha.getSources`, `bivrotha.getWarehouseConnections`.
<!-- facts:terraform-coverage:pulumi:end -->

A journey definition takes a send step's `recommend` block and `sendAt`/`send_at` at the neighbours' hour (`{lookalike = "best_send_hour", fallback_hour = 9}`) as it does in Terraform; the `bivrotha_journey` digest example (`examples/resources/bivrotha_journey/digest.tf` in the Terraform provider) is the same definition passed to `bivrotha.Journey` as `JSON.stringify({...})`.

This repository is a read-only mirror of the package in the Bivrotha monorepo. Open issues [here](https://github.com/bivrotha-dev/bivrotha-pulumi/issues/new?template=sdk.yml); changes land upstream and sync automatically.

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

// aspect overrides (docs/concepts/aspects.md): unset fields keep the standard value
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

CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) runs these on every push. Tags `v*` publish the plugin binaries to GitHub releases and, when the repository variables are set, the language SDKs to npm, PyPI and NuGet.
