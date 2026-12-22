# Changelog

All notable changes to this SDK. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [semver](https://semver.org/) (see STABILITY.md).

## 0.4.0 - 2026-12-18

### Added

- `AspectOverride` (from `bivrotha_aspect_override`): disable, relabel or re-purpose a standard aspect for the org.

## [0.5.0] - 2026-12-22

### Added

- Pending (PF-P17): `InterestSettings` (from `bivrotha_interest_settings`) and the new fields of `ProfileChangeSettings` and `Property` come with the next `make tfgen`, which regenerates `provider/schema.json` and `bridge-metadata.json`; they are not in this package until then.
- The package registers each resource it manages in the config safety net (`PUT /api/v1/config/state`, `source` `pulumi`), so locks (`409 managed_by_code`, "Managed by Pulumi"), approvals and drift marks apply to Pulumi-managed resources. New provider config `lock` (default `true`, env `BIVROTHA_LOCK`) and `source` (default `pulumi`, env `BIVROTHA_SOURCE`).
- `ConnectorInbound` (from `bivrotha_connector_inbound`): the inbound mapping of a signed-envelope source. The schema is regenerated with `make tfgen`.

### Added

- `PropertyAppClients` (from `bivrotha_property_app_clients`): a property's native apps (`appClients`) and what a public-key call with no Origin must prove (`appWriteMode`: `open`, `visitor_token`, `attested`).

### Added

- `Org` (from `bivrotha_org`): `supportAccess` (`allowed`, `on_approval` or `never`, default `on_approval`): whether Bivrotha staff may ask for time-boxed access to the org.
- `Org` (from `bivrotha_org`): the org's notice contacts by category (`technicalContacts`, `billingContacts`, `securityContacts`, `privacyContacts`).
- `Milestones` (from `bivrotha_milestones`): the org's first-time events in stage order (MK-18).
- `LookalikeConfig` and `LookalikeSeed` (from `bivrotha_lookalike_config` / `bivrotha_lookalike_seed`).
- Provider generated from the Terraform provider with pulumi-terraform-bridge; npm, PyPI, NuGet and Go packages.
