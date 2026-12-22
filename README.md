# Bivrotha Pulumi provider

Manage Bivrotha as code with Pulumi. The package is generated from the Terraform provider with pulumi-terraform-bridge, so the two cover the same resources. Which `bivrotha apply` YAML kind each resource matches is in [config coverage](https://bivrotha.com/docs/reference/config-coverage).

<!-- facts:terraform-coverage:pulumi:start -->
Resources (106): `bivrotha.AccountExportSchedule`, `bivrotha.AlertChannel`, `bivrotha.AlertRule`, `bivrotha.AnalyticsDimension`, `bivrotha.AnalyticsDimensions`, `bivrotha.AnalyticsMonitor`, `bivrotha.AnalyticsSettings`, `bivrotha.ApiKey`, `bivrotha.AspectDomainOverride`, `bivrotha.AspectMapping`, `bivrotha.AspectOverride`, `bivrotha.AttributionCode`, `bivrotha.AttributionSettings`, `bivrotha.AttributionTouchType`, `bivrotha.Audience`, `bivrotha.AudienceDestination`, `bivrotha.BillingIdentity`, `bivrotha.BillingLimits`, `bivrotha.CampaignLink`, `bivrotha.Catalog`, `bivrotha.CatalogCategoryMap`, `bivrotha.CatalogFeed`, `bivrotha.CatalogSynonyms`, `bivrotha.CatalogTriggers`, `bivrotha.CompletenessSet`, `bivrotha.ComputedTrait`, `bivrotha.ComputedTraitSet`, `bivrotha.ConnectorInbound`, `bivrotha.ConnectorSource`, `bivrotha.ConsentCategoryMap`, `bivrotha.ConsentRegionGroup`, `bivrotha.ConsentScope`, `bivrotha.ConsentSettings`, `bivrotha.ConsentSigningKeys`, `bivrotha.CustomAspect`, `bivrotha.Dashboard`, `bivrotha.Destination`, `bivrotha.EventPolicy`, `bivrotha.EventUnit`, `bivrotha.Experiment`, `bivrotha.ExplainTemplate`, `bivrotha.Flag`, `bivrotha.FunctionDestination`, `bivrotha.GroupBenchmark`, `bivrotha.GroupTokenPolicy`, `bivrotha.Handoff`, `bivrotha.Hostname`, `bivrotha.HttpDestination`, `bivrotha.IdentityKind`, `bivrotha.IdentityRules`, `bivrotha.InterestAlias`, `bivrotha.InterestSettings`, `bivrotha.Journey`, `bivrotha.JourneySettings`, `bivrotha.LogDrain`, `bivrotha.LookalikeConfig`, `bivrotha.LookalikeSeed`, `bivrotha.LookalikeUrlMap`, `bivrotha.Mapping`, `bivrotha.MappingValues`, `bivrotha.Member`, `bivrotha.MemberPolicy`, `bivrotha.Milestones`, `bivrotha.Monitor`, `bivrotha.NetworkControls`, `bivrotha.Org`, `bivrotha.OrgPolicy`, `bivrotha.Prediction`, `bivrotha.PreferenceCentre`, `bivrotha.PreferenceDefinition`, `bivrotha.PreferenceTopic`, `bivrotha.ProfileChangeSettings`, `bivrotha.ProfilePanel`, `bivrotha.ProfileStateRules`, `bivrotha.Property`, `bivrotha.PropertyAppClients`, `bivrotha.PropertyConversions`, `bivrotha.PropertyGroup`, `bivrotha.PropertyOrigins`, `bivrotha.PropertyWriteProof`, `bivrotha.PullSource`, `bivrotha.RecommendSettings`, `bivrotha.RecommendationSlot`, `bivrotha.Report`, `bivrotha.RetentionPolicy`, `bivrotha.RightsPolicy`, `bivrotha.RiskFlagKey`, `bivrotha.Role`, `bivrotha.Schema`, `bivrotha.SchemaSettings`, `bivrotha.ScimGroupMappings`, `bivrotha.Score`, `bivrotha.SdkConfig`, `bivrotha.SenderDomain`, `bivrotha.ServiceAccount`, `bivrotha.ServiceAccountFederation`, `bivrotha.ServiceAccountToken`, `bivrotha.Source`, `bivrotha.Team`, `bivrotha.TeamGrant`, `bivrotha.Transformation`, `bivrotha.VaultKey`, `bivrotha.WarehouseConnection`, `bivrotha.WarehouseExport`, `bivrotha.WarehouseModel`, `bivrotha.Webhook`.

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
