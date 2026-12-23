## Unreleased

## v1.66.0

FEATURES:
- `resource/auth0_organization_template` - Add resource to manage organization templates (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `resource/auth0_organization_template_assignment` - Add resource to assign an organization template to an organization (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `data-source/auth0_organization_template` - Add data source to look up an organization template by `template_id` or by the `organization_id` of the organization that uses it (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `data-source/auth0_organization_template_organizations` - Add data source to list the IDs of the organizations that use an organization template (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `resource/auth0_connection_profile` - Add `provisioning` block with `scim.tokens` and `google_workspace.sync_users`, on the profile and on each `strategy_overrides` strategy (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `resource/auth0_connection_profile` - Add `domain_aliases_config` block with `domain_verification` (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `resource/auth0_connection_profile` - Add `directory_sync` as a supported `enabled_features` value (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `data-source/auth0_connection_profile` - Expose `provisioning`, `domain_aliases_config` and `directory_sync` (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `data-source/auth0_role` - Read an Auth0-managed System Role by setting `owner_id` to `auth0` (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))
- `resource/auth0_metric_stream` - Add resource to manage Auth0 Metric Streams that send API request metrics to Datadog, an OTLP endpoint or CloudWatch; any change to `destination` replaces the stream (EA only) ([#1833](https://github.com/auth0/terraform-provider-auth0/pull/1833))
- `data-source/auth0_metric_stream` - Add data source to look up a metric stream by ID (EA only) ([#1833](https://github.com/auth0/terraform-provider-auth0/pull/1833))

ENHANCEMENTS:
- `resource/auth0_role` - Reject the import of an Auth0-managed System Role (`owner_id` is `auth0`); use the `auth0_role` data source to read it (EA only) ([#1824](https://github.com/auth0/terraform-provider-auth0/pull/1824))

## v1.65.0

FEATURES:
- `resource/auth0_workload_identity_issuer` - Add resource to manage workload identity issuers for workload federation (EA only) ([#1811](https://github.com/auth0/terraform-provider-auth0/pull/1811))
- `data-source/auth0_workload_identity_issuer` - Add data source to look up a workload identity issuer by `issuer_id` or `issuer` (EA only) ([#1811](https://github.com/auth0/terraform-provider-auth0/pull/1811))
- `resource/auth0_client` - Add `client_authentication_methods.workload_federation` block with `issuer_id` and `rules` to authenticate a client with a workload identity issuer; adding or removing the block replaces the client (EA only) ([#1811](https://github.com/auth0/terraform-provider-auth0/pull/1811))
- `data-source/auth0_client` - Expose `client_authentication_methods.workload_federation` (EA only) ([#1811](https://github.com/auth0/terraform-provider-auth0/pull/1811))
- `resource/auth0_action` / `data-source/auth0_action` - Add `node26` as a supported `runtime` value ([#1822](https://github.com/auth0/terraform-provider-auth0/pull/1822))
- `resource/auth0_connection` - Add `options.freeform_scopes` to request custom OAuth 2.0 scopes on `google-oauth2` connections, and add 35 Google permission flags to `options.scopes` ([#1816](https://github.com/auth0/terraform-provider-auth0/pull/1816))

BUG FIXES:
- `resource/auth0_connection` - Fix the perpetual diff when `password_policy = "none"` is set, because the API stores `none` as `null` ([#1816](https://github.com/auth0/terraform-provider-auth0/pull/1816))
- `resource/auth0_connection` / `resource/auth0_resource_server` - Mark `signing_key.key`, `decryption_key.key`, `consumer_secret`, `session_key` and `signing_secret` as sensitive so Terraform hides them in plan, apply and show output; outputs and `for_each` keys that use these values now need `sensitive = true` or a non-secret key ([#1808](https://github.com/auth0/terraform-provider-auth0/pull/1808))
- `resource/auth0_resource_server` - Skip `name` on update and suppress `name` diffs for system resource servers such as the My Account API and the My Organization API, so later updates no longer fail ([#1817](https://github.com/auth0/terraform-provider-auth0/pull/1817))
- `resource/auth0_resource_server` - Remove the default `authorization_policy` of the My Account API when an empty `authorization_policy {}` block is set; an omitted block still keeps it (EA only) ([#1819](https://github.com/auth0/terraform-provider-auth0/pull/1819))
- `resource/auth0_log_stream` - Update the documented `filters` categories to match the Management API: remove `auth.ancillary.fail` and `auth.ancillary.success`, and add `scim.event`, `actions`, `agent_gateway.authentication.fail`, `agent_gateway.operation.fail` and `agent_gateway.operation.success` ([#1820](https://github.com/auth0/terraform-provider-auth0/pull/1820))

## v1.64.0

FEATURES:
- `resource/auth0_client` - Add `google_account_linking` block with `allow_streamlined_linking` to configure Google streamlined account linking (EA only) ([#1804](https://github.com/auth0/terraform-provider-auth0/pull/1804))
- `data-source/auth0_client` - Expose `google_account_linking` (EA only) ([#1804](https://github.com/auth0/terraform-provider-auth0/pull/1804))
- `data-source/auth0_clients` - Expose `google_account_linking` in client list results (EA only) ([#1804](https://github.com/auth0/terraform-provider-auth0/pull/1804))
- `resource/auth0_client` - Add `express_configuration.okta_oin_listing_url` to set the Okta Integration Network listing URL ([#1806](https://github.com/auth0/terraform-provider-auth0/pull/1806))
- `data-source/auth0_client` - Expose `express_configuration.okta_oin_listing_url` ([#1806](https://github.com/auth0/terraform-provider-auth0/pull/1806))
- `data-source/auth0_clients` - Expose `express_configuration.okta_oin_listing_url` in client list results ([#1806](https://github.com/auth0/terraform-provider-auth0/pull/1806))
- `resource/auth0_client_cimd` - Add `agent_id` to link a client to an agent (EA only) ([#1809](https://github.com/auth0/terraform-provider-auth0/pull/1809))
- `resource/auth0_client_cimd` - Add `fedcm_login` block with `google.is_enabled` (EA only) ([#1809](https://github.com/auth0/terraform-provider-auth0/pull/1809))
- `resource/auth0_client_cimd` - Add `identity_assertion_authorization_grant` block to configure the ID-JAG exchange for Cross-App Access (EA only) ([#1809](https://github.com/auth0/terraform-provider-auth0/pull/1809))
- `resource/auth0_client_cimd` - Add `oidc_support` block to configure allowed OIDC scopes (EA only) ([#1809](https://github.com/auth0/terraform-provider-auth0/pull/1809))

BUG FIXES:
- `resource/auth0_tenant` - Stop clearing the tenant `error_page` managed by `auth0_pages` when the `error_page` block is omitted; configure the error page in only one of the two resources ([#1807](https://github.com/auth0/terraform-provider-auth0/pull/1807))
- `data-source/auth0_custom_domains` - Return `is_default` for each custom domain ([#1805](https://github.com/auth0/terraform-provider-auth0/pull/1805))
- `provider` - Disable the go-auth0 v3 SDK retries so requests from v3 management client resources are retried by the provider HTTP client ([#1801](https://github.com/auth0/terraform-provider-auth0/pull/1801))

## v1.63.0

FEATURES:
- `resource/auth0_client` - Add `oidc_support` to configure allowed OIDC scopes ([#1798](https://github.com/auth0/terraform-provider-auth0/pull/1798))
- `data-source/auth0_client` - Expose `oidc_support` ([#1798](https://github.com/auth0/terraform-provider-auth0/pull/1798))
- `data-source/auth0_clients` - Expose `oidc_support` in client list results ([#1798](https://github.com/auth0/terraform-provider-auth0/pull/1798))
- `resource/auth0_client_profile` - Add `client_configuration.oidc_support.default_value` for matched clients ([#1798](https://github.com/auth0/terraform-provider-auth0/pull/1798))
- `data-source/auth0_client_profile` - Expose `client_configuration.oidc_support.default_value` ([#1798](https://github.com/auth0/terraform-provider-auth0/pull/1798))
- `resource/auth0_connection` - Add Cross-App Access requesting-app support for `samlp` connections (EA only) ([#1796](https://github.com/auth0/terraform-provider-auth0/pull/1796))
- `resource/auth0_connection` - Add `options.authentication_methods.passkey.signup_behavior` to allow or block passkeys during signup (EA only) ([#1793](https://github.com/auth0/terraform-provider-auth0/pull/1793))
- `data-source/auth0_connection` - Expose `options.authentication_methods.passkey.signup_behavior` (EA only) ([#1793](https://github.com/auth0/terraform-provider-auth0/pull/1793))
- `resource/auth0_attack_protection` - Add `brute_force_protection.form_submission_mode` to control automatic or manual unblock form submission (EA only) ([#1797](https://github.com/auth0/terraform-provider-auth0/pull/1797))
- `data-source/auth0_attack_protection` - Expose `brute_force_protection.form_submission_mode` (EA only) ([#1797](https://github.com/auth0/terraform-provider-auth0/pull/1797))

BUG FIXES:
- `resource/auth0_organization_client_grant` / `data-source/auth0_organization` - Read every page of organization client grants instead of only the first page ([#1777](https://github.com/auth0/terraform-provider-auth0/pull/1777))
- `resource/auth0_organization_members` - Add and remove members in batches of 10 to respect the Management API limit ([#1788](https://github.com/auth0/terraform-provider-auth0/pull/1788))
- `resource/auth0_branding` - Read and delete branding on tenants without Universal Login template support by treating template 402 responses as no template ([#1742](https://github.com/auth0/terraform-provider-auth0/pull/1742))

## v1.62.0

FEATURES:
- `resource/auth0_agent` - Add resource to manage agents (EA only) ([#1765](https://github.com/auth0/terraform-provider-auth0/pull/1765))
- `data-source/auth0_agent` - Add data source to look up an agent (EA only) ([#1765](https://github.com/auth0/terraform-provider-auth0/pull/1765))
- `resource/auth0_client` - Add `agent_id` to link a client to an agent (EA only) ([#1765](https://github.com/auth0/terraform-provider-auth0/pull/1765))
- `data-source/auth0_client` - Expose `agent_id` for clients linked to an agent (EA only) ([#1765](https://github.com/auth0/terraform-provider-auth0/pull/1765))
- `data-source/auth0_clients` - Expose `agent_id` in client list results (EA only) ([#1765](https://github.com/auth0/terraform-provider-auth0/pull/1765))
- `resource/auth0_portal` - Add resource to manage portals and their pages (EA only) ([#1783](https://github.com/auth0/terraform-provider-auth0/pull/1783))
- `data-source/auth0_portal` - Add data source to look up a portal by `id` (EA only) ([#1783](https://github.com/auth0/terraform-provider-auth0/pull/1783))
- `resource/auth0_branding_theme` - Add `colors.read_only_background` ([#1787](https://github.com/auth0/terraform-provider-auth0/pull/1787))
- `data-source/auth0_branding_theme` - Expose `colors.read_only_background` ([#1787](https://github.com/auth0/terraform-provider-auth0/pull/1787))
- `resource/auth0_email_provider` - Add `resend` as an email provider using `credentials.api_key` ([#1771](https://github.com/auth0/terraform-provider-auth0/pull/1771))

BUG FIXES:
- `resource/auth0_connection` - Preserve `options.assertion_decryption_settings` on `samlp` and `pingfederate` connections when omitted from the configuration ([#1775](https://github.com/auth0/terraform-provider-auth0/pull/1775))

## v1.61.0

FEATURES:
- `resource/auth0_connection` - Add `options.otp_settings` with email and phone `otp_length` and `otp_expiry` settings for database connections (EA only) ([#1696](https://github.com/auth0/terraform-provider-auth0/pull/1696))
- `data-source/auth0_connection` - Expose database connection `options.otp_settings` for email and phone (EA only) ([#1696](https://github.com/auth0/terraform-provider-auth0/pull/1696))
- `resource/auth0_tenant` - Add `client_id_metadata_document_dynamic_registration_supported` to enable dynamic CIMD client registration (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `data-source/auth0_tenant` - Expose `client_id_metadata_document_dynamic_registration_supported` (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `resource/auth0_client_cimd` - Support importing dynamically registered CIMD clients and expose their `external_metadata_status` (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `resource/auth0_client` - Expose `external_metadata_status` for CIMD-registered clients (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `data-source/auth0_client` - Expose `external_metadata_status` for CIMD-registered clients (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `data-source/auth0_clients` - Expose CIMD metadata and signing key URL in client list results (EA only) ([#1766](https://github.com/auth0/terraform-provider-auth0/pull/1766))
- `resource/auth0_resource_server` - Add `type` for Universal Commerce Protocol resource servers; only one typed resource server is allowed per tenant (EA only) ([#1772](https://github.com/auth0/terraform-provider-auth0/pull/1772))
- `data-source/auth0_resource_server` - Expose Universal Commerce Protocol resource server `type` (EA only) ([#1772](https://github.com/auth0/terraform-provider-auth0/pull/1772))

BUG FIXES:
- `resource/auth0_user` - Replace the user when `connection_name` changes instead of attempting an API update that fails; this change plans a destroy and create ([#1774](https://github.com/auth0/terraform-provider-auth0/pull/1774))

## v1.60.0

FEATURES:
- `resource/auth0_client_profile` – Add resource to manage client profiles (EA only) ([#1756](https://github.com/auth0/terraform-provider-auth0/pull/1756))
- `data-source/auth0_client_profile` – Add data source to look up a client profile (EA only) ([#1756](https://github.com/auth0/terraform-provider-auth0/pull/1756))
- `resource/auth0_experiment_feature_flag` – Add resource to manage Experiment Center feature flags, including `variations` blocks with parameter overrides (EA only) ([#1733](https://github.com/auth0/terraform-provider-auth0/pull/1733)) ([#1751](https://github.com/auth0/terraform-provider-auth0/pull/1751))
- `data-source/auth0_experiment_feature_flag` – Add data source to look up an Experiment Center feature flag (EA only) ([#1733](https://github.com/auth0/terraform-provider-auth0/pull/1733)) ([#1751](https://github.com/auth0/terraform-provider-auth0/pull/1751))
- `resource/auth0_experiment_segment` – Add resource to manage Experiment Center segments (EA only) ([#1752](https://github.com/auth0/terraform-provider-auth0/pull/1752))
- `data-source/auth0_experiment_segment` – Add data source to look up an Experiment Center segment (EA only) ([#1752](https://github.com/auth0/terraform-provider-auth0/pull/1752))
- `resource/auth0_experiment` – Add resource to manage Experiment Center experiments with percentage or segment allocation strategies (EA only) ([#1757](https://github.com/auth0/terraform-provider-auth0/pull/1757))
- `data-source/auth0_experiment` – Add data source to look up an Experiment Center experiment (EA only) ([#1757](https://github.com/auth0/terraform-provider-auth0/pull/1757))
- `resource/auth0_user` – Add write-only `password_wo` and `password_wo_version` attributes so the password is never stored in Terraform state ([#1769](https://github.com/auth0/terraform-provider-auth0/pull/1769))

ENHANCEMENTS:
- `resource/auth0_client_cimd` – Add `organization_usage` and `organization_require_behavior` attributes ([#1768](https://github.com/auth0/terraform-provider-auth0/pull/1768))

BUG FIXES:
- `resource/auth0_client` – Set a default `token_endpoint_auth_method` when enabling `is_token_endpoint_ip_header_trusted` on an existing client with no stored method, preventing an HTTP 400 from the Auth0 API ([#1749](https://github.com/auth0/terraform-provider-auth0/pull/1749))
- `resource/auth0_prompt_screen_partial` / `resource/auth0_prompt_screen_renderer` – Validate that the import ID is formatted as `<prompt_type>:<screen_name>` ([#1761](https://github.com/auth0/terraform-provider-auth0/pull/1761))

## v1.59.0

FEATURES:
- `resource/auth0_attack_protection` – Add `phone_provider_protection` block with `type` attribute (`exponential` | `default`) to manage the SMS MFA enrollment backoff strategy (EA only) ([#1746](https://github.com/auth0/terraform-provider-auth0/pull/1746))
- `data-source/auth0_attack_protection` – Expose `phone_provider_protection` block (EA only) ([#1746](https://github.com/auth0/terraform-provider-auth0/pull/1746))
- `resource/auth0_resource_server` – Add `require_consent_non_repudiation` boolean attribute; when `true`, the authorization server rejects consent decisions not signed with the client's private key (EA only) ([#1738](https://github.com/auth0/terraform-provider-auth0/pull/1738))
- `data-source/auth0_resource_server` – Expose `require_consent_non_repudiation` (EA only) ([#1738](https://github.com/auth0/terraform-provider-auth0/pull/1738))

ENHANCEMENTS:
- `resource/auth0_client` – Add `my-account` as an accepted value for `async_approval_notification_channels` ([#1738](https://github.com/auth0/terraform-provider-auth0/pull/1738))

BUG FIXES:
- `resource/auth0_action` – Preserve secrets when migrating from `secrets` to `secrets_wo` in a single `apply`; the previous branch expanded the now-empty `secrets` block and silently cleared all deployed Action secrets ([#1744](https://github.com/auth0/terraform-provider-auth0/pull/1744))

## v1.58.1

ENHANCEMENTS:
- `resource/auth0_client` – Add plan-time validation enforcing that `refresh_token.idle_token_lifetime` is less than `refresh_token.token_lifetime` ([#1727](https://github.com/auth0/terraform-provider-auth0/pull/1727))

BUG FIXES:
- `resource/auth0_guardian` – Surface missing entitlement as a non-fatal warning for `phone_settings`, `email_settings`, and `settings` blocks, allowing `apply` to succeed on tenants without the required add-on (EA only) ([#1737](https://github.com/auth0/terraform-provider-auth0/pull/1737))
- `resource/auth0_resource_server` – Remove client-side range validator from `token_lifetime_for_anonymous_access_tokens` that incorrectly rejected unset/zero values during config generation (EA only) ([#1739](https://github.com/auth0/terraform-provider-auth0/pull/1739))

## v1.58.0

FEATURES:
- `resource/auth0_tenant` – Add `sessions.anonymous` block with `lifetime_in_minutes` and `activate_cookie` attributes for managing anonymous session lifetime and activation (EA only) ([#1712](https://github.com/auth0/terraform-provider-auth0/pull/1712))
- `resource/auth0_client` – Add `anonymous_sessions` block with `active` attribute to opt a client into anonymous session support; removing the block clears the setting on the API (EA only) ([#1712](https://github.com/auth0/terraform-provider-auth0/pull/1712))
- `resource/auth0_resource_server` – Add `subject_type_authorization.anonymous_user.policy` and `token_lifetime_for_anonymous_access_tokens` for anonymous user authorization settings (EA only) ([#1712](https://github.com/auth0/terraform-provider-auth0/pull/1712))
- `resource/auth0_client_grant` – Add `anonymous_user` as an accepted value for `subject_type` (EA only) ([#1712](https://github.com/auth0/terraform-provider-auth0/pull/1712))
- `resource/auth0_resource_server` – Add `access_token` block with `claims_mapping.custom_claims` (a list of `{ name, expression }` rules, max 20) for custom claims mapping into resource server access tokens (EA only) ([#1721](https://github.com/auth0/terraform-provider-auth0/pull/1721))
- `data-source/auth0_resource_server` – Expose `access_token` block with `claims_mapping.custom_claims` (EA only) ([#1721](https://github.com/auth0/terraform-provider-auth0/pull/1721))
- `resource/auth0_client` – Add `enforce_permission_ceiling` and `enforce_self_assignment_restriction` boolean attributes to `my_organization_configuration` for member management controls (EA only) ([#1720](https://github.com/auth0/terraform-provider-auth0/pull/1720))

ENHANCEMENTS:
- `resource/auth0_guardian` – Add `settings` block with `display_remember_me_checkbox`, `remember_me_default_value`, `mfa_session_inactivity_timeout`, and `mfa_session_overall_timeout` for advanced MFA session configuration ([#1684](https://github.com/auth0/terraform-provider-auth0/pull/1684))
- `resource/auth0_guardian` – Add `phone_settings` and `email_settings` blocks with `otp_length` and `otp_expiration_time` for per-factor OTP configuration ([#1684](https://github.com/auth0/terraform-provider-auth0/pull/1684))
- `resource/auth0_guardian` – Surface missing Adaptive MFA entitlement as a non-fatal warning instead of a hard error, allowing `apply` to succeed on tenants without the add-on ([#1716](https://github.com/auth0/terraform-provider-auth0/pull/1716))
- `resource/auth0_risk_assessments` – Surface missing Adaptive MFA entitlement as a non-fatal warning ([#1716](https://github.com/auth0/terraform-provider-auth0/pull/1716))
- `resource/auth0_risk_assessments_new_device` – Surface missing Adaptive MFA entitlement as a non-fatal warning ([#1716](https://github.com/auth0/terraform-provider-auth0/pull/1716))
- `resource/auth0_prompt_screen_partials` – Add `confirmation` as an accepted `prompt_type` value ([#1710](https://github.com/auth0/terraform-provider-auth0/pull/1710))
- `resource/auth0_prompt_custom_text` – Add `confirmation` as an accepted prompt value ([#1710](https://github.com/auth0/terraform-provider-auth0/pull/1710))
- `resource/auth0_action` – Add `post-credential-validation` as an accepted `trigger` value (limited release; enabled per tenant by Auth0) ([#1714](https://github.com/auth0/terraform-provider-auth0/pull/1714))

BUG FIXES:
- `resource/auth0_action` – Add `status` as a `Computed` attribute; a `deploy = true` action stuck in `failed` state now surfaces a replacement plan instead of silently reporting no changes ([#1705](https://github.com/auth0/terraform-provider-auth0/pull/1705))
- `resource/auth0_user_attribute_profile` – Preserve the configured order of `user_attributes` to eliminate perpetual plan drift when the attribute order differs from alphabetical ([#1711](https://github.com/auth0/terraform-provider-auth0/pull/1711))
- `resource/auth0_log_stream` – Preserve `pii_config` when updating other fields (e.g. `filters`), preventing silent resets of PII obfuscation settings ([#1713](https://github.com/auth0/terraform-provider-auth0/pull/1713))

## v1.57.0

FEATURES:
- `resource/auth0_network_acl_key` – Add resource to manage HMAC-SHA256 signing keys for Network ACL HTTP Message Signature verification (EA only) ([#1698](https://github.com/auth0/terraform-provider-auth0/pull/1698))
- `data-source/auth0_network_acl_key` – Add data source to look up a Network ACL signing key by ID (EA only) ([#1698](https://github.com/auth0/terraform-provider-auth0/pull/1698))
- `resource/auth0_network_acl` – Add `http_message_signature` block to `match`/`not_match` in `rule` for HMAC signature-based ACL matching against Network ACL keys. (EA only) ([#1698](https://github.com/auth0/terraform-provider-auth0/pull/1698))
- `data-source/auth0_network_acl` / `data-source/auth0_network_acls` – Expose `http_message_signature` in read output when present. (EA only) ([#1698](https://github.com/auth0/terraform-provider-auth0/pull/1698))
- `resource/auth0_network_acl` / `data-source/auth0_network_acl` – Add `match_all` boolean to `rule` for unconditional matching regardless of traffic signals; mutually exclusive with `match` and `not_match`. ([#1702](https://github.com/auth0/terraform-provider-auth0/pull/1702))
- `resource/auth0_client` – Add `client_id` attribute to set a custom client identifier at creation time; changes force a new resource. (EA only) ([#1697](https://github.com/auth0/terraform-provider-auth0/pull/1697))
- `resource/auth0_client` – Add support to manage `b2b_integration_configuration` for Enterprise Connect with `integration_type` and `sso_profiles` (EA only) ([#1699](https://github.com/auth0/terraform-provider-auth0/pull/1699))
- `data-source/auth0_client` – Expose `b2b_integration_configuration` (EA only) ([#1699](https://github.com/auth0/terraform-provider-auth0/pull/1699))

ENHANCEMENTS:
- `resource/auth0_prompt_screen_renderer` – Add `confirmation` prompt and its `confirmation` screen ([#1695](https://github.com/auth0/terraform-provider-auth0/pull/1695))
- `resource/auth0_connection` – Add write-only `options_client_secret_wo` and `options_client_secret_wo_version` attributes so the connection client secret can be set without persisting it to state; mutually exclusive with `options.client_secret` ([#1690](https://github.com/auth0/terraform-provider-auth0/pull/1690))
- `resource/auth0_email_template` – Add `auth_email_by_code` as an allowed value for the `template` attribute ([#1692](https://github.com/auth0/terraform-provider-auth0/pull/1692))

## v1.56.0

FEATURES:
- `resource/auth0_connection` – Add `oidc_metadata` support on `oidc` and `okta` strategies, with automatic suppression of server-injected defaults that would otherwise cause spurious diffs ([#1679](https://github.com/auth0/terraform-provider-auth0/pull/1679))
- `resource/auth0_connection_profile` – Add `cross_app_access_resource_app` support (EA only) ([#1688](https://github.com/auth0/terraform-provider-auth0/pull/1688))
- `resource/auth0_client` – Add `third_party_client_access` support to `my_organization_configuration` (EA only) ([#1688](https://github.com/auth0/terraform-provider-auth0/pull/1688))

ENHANCEMENTS:
- `resource/auth0_prompt_screen_renderer` – Add `brute-force-protection` prompt and its `brute-force-protection-unblock`, `brute-force-protection-unblock-failure`, `brute-force-protection-unblock-success` screens ([#1677](https://github.com/auth0/terraform-provider-auth0/pull/1677))
- `data-source/auth0_connection` – Add `hide_client_secret` to keep `options.client_secret` out of state ([#1685](https://github.com/auth0/terraform-provider-auth0/pull/1685))

BUG FIXES:
- `resource/auth0_organization_connection` – Mark `organization_id` and `connection_id` as `ForceNew` so that changing either recreates the resource instead of attempting an impossible in-place update ([#1681](https://github.com/auth0/terraform-provider-auth0/pull/1681))
- `resource/auth0_connection_client` / `data-source/auth0_connection` – Filter out clients whose status is explicitly disabled when reading the enabled-client list, preventing phantom associations from appearing in state ([#1687](https://github.com/auth0/terraform-provider-auth0/pull/1687))

## v1.55.0

FEATURES:
- `resource/auth0_organization_client` – Add resource to manage a single client (application) association of an organization, with `use_for_member_access` (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `resource/auth0_organization_clients` – Add authoritative resource to manage all client (application) associations of an organization, up to the 100-client limit (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_organization_client` – Add data source to retrieve a single organization-client association (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_organization_clients` – Add data source to retrieve all client associations for an organization (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_organizations` – Add data source to retrieve all organizations of the tenant, with `include_client_association_for` to also return each organization's association with a given client (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_client_grant_organizations` – Add data source to retrieve all organizations associated with a client grant (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_user_organizations` – Add data source to retrieve all organization memberships for a user (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_organization_role_members` – Add data source to retrieve the organization members with a direct assignment of a role (EA only) ([#1674](https://github.com/auth0/terraform-provider-auth0/pull/1674))
- `data-source/auth0_organization_role_groups` – Add data source to retrieve the groups assigned to a role within an organization (EA only) ([#1674](https://github.com/auth0/terraform-provider-auth0/pull/1674))

ENHANCEMENTS:
- `resource/auth0_organization` – Add `is_app_entitlement_active` to control whether members of the organization can access applications associated with it (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `data-source/auth0_organization` – Expose `is_app_entitlement_active` (EA only) ([#1675](https://github.com/auth0/terraform-provider-auth0/pull/1675))
- `resource/auth0_role` – Add `type` and `owner_id` to scope a role to a single organization. Both are create-only, so changing either forces a new role (EA only) ([#1674](https://github.com/auth0/terraform-provider-auth0/pull/1674))
- `data-source/auth0_role` – Add `type` and `owner_id` to disambiguate a lookup by `name`, since several organizations can own a role of the same name (EA only) ([#1674](https://github.com/auth0/terraform-provider-auth0/pull/1674))
- `resource/auth0_client_credentials` – Add `token_vault_privileged_access` block to configure a client as a Token Vault privileged worker (EA only) ([#1673](https://github.com/auth0/terraform-provider-auth0/pull/1673))
- `resource/auth0_connection_directory_synchronized_groups` – Add `groups` block with `id`, `name`, `email` and `direct_members_count`, superseding the ID-only `group_ids`. Updates now send only the changed groups, batched by 100, and duplicate IDs are rejected at plan time ([#1672](https://github.com/auth0/terraform-provider-auth0/pull/1672))
- `data-source/auth0_connection_directory_synchronized_groups` – Expose `groups` with group metadata, and add `query` for a prefix search on `name` or `email` ([#1672](https://github.com/auth0/terraform-provider-auth0/pull/1672))

BUG FIXES:
- `resource/auth0_client_credentials` – Scope credential operations to the credentials tracked in state, so creates, rotations, `authentication_method` switches and destroys no longer act on unmanaged credentials ([#1668](https://github.com/auth0/terraform-provider-auth0/pull/1668))
- `resource/auth0_client_credentials` – Match `private_key_jwt` credentials on `name` as well, so credentials differing only by name are no longer treated as one, and detach a renamed credential before recreating it when both share the same public key ([#1666](https://github.com/auth0/terraform-provider-auth0/pull/1666))

NOTES:
- `resource/auth0_connection_directory_synchronized_groups` / `data-source/auth0_connection_directory_synchronized_groups` – Promote from Early Access to general availability ([#1672](https://github.com/auth0/terraform-provider-auth0/pull/1672))
- `resource/auth0_connection_directory` / `data-source/auth0_connection_directory` – Promote `synchronize_groups` from Early Access to general availability ([#1672](https://github.com/auth0/terraform-provider-auth0/pull/1672))
- `resource/auth0_connection_directory_synchronized_groups` – Deprecate `group_ids` in favor of `groups`; the two are mutually exclusive and existing configurations keep working ([#1672](https://github.com/auth0/terraform-provider-auth0/pull/1672))
- `resource/auth0_connection` – Clarify the `use_oauth_spec_scope` description ([#1667](https://github.com/auth0/terraform-provider-auth0/pull/1667))

## v1.54.1

BUG FIXES:
- `resource/auth0_connection` – Fix updates failing with `cannot patch unique property on email attribute` on `auth0` connections whose `options.attributes.email.unique` is `false`. The Management API reads a missing `unique` as `true`, so any change to an unrelated option was rejected ([#1669](https://github.com/auth0/terraform-provider-auth0/pull/1669))

## v1.54.0

FEATURES:
- `resource/auth0_connection` – Add `cross_app_access_requesting_app` block for Cross-App Access (XAA) on `oidc`/`okta` strategies (EA only) ([#1648](https://github.com/auth0/terraform-provider-auth0/pull/1648))
- `resource/auth0_client` – Add `identity_assertion_authorization_grant` block for the ID-JAG exchange used by XAA (EA only) ([#1658](https://github.com/auth0/terraform-provider-auth0/pull/1658))
- `resource/auth0_connection` – Add `cross_app_access_resource_app` block and expose the `oidc_metadata` option on `samlp` strategy (EA only) ([#1658](https://github.com/auth0/terraform-provider-auth0/pull/1658))
- `resource/auth0_network_acl` – Add `auth0_managed` attribute on `match`/`not_match` blocks for Auth0-curated blocklists (EA only) ([#1653](https://github.com/auth0/terraform-provider-auth0/pull/1653))
- `resource/auth0_branding_theme` – Add `identifiers` block for identifier input display settings ([#1638](https://github.com/auth0/terraform-provider-auth0/pull/1638))
- `resource/auth0_tenant` – Add `country_codes` block for phone identifier country-code filtering ([#1638](https://github.com/auth0/terraform-provider-auth0/pull/1638))

ENHANCEMENTS:
- `provider` – Emit a warning when a resource 404s on read (deleted outside Terraform) explaining it was removed from state ([#1654](https://github.com/auth0/terraform-provider-auth0/pull/1654))
- `data-source/auth0_client` – Add `hide_client_secret` to keep `client_secret` out of state ([#1652](https://github.com/auth0/terraform-provider-auth0/pull/1652))
- `data-source/auth0_clients` – Add `hide_client_secret` to keep `client_secret` out of state for all returned clients ([#1652](https://github.com/auth0/terraform-provider-auth0/pull/1652))
- `resource/auth0_attack_protection` – Surface missing Bot Detection/Captcha entitlements as non-fatal warnings ([#1661](https://github.com/auth0/terraform-provider-auth0/pull/1661))

NOTES:
- `resource/auth0_client` – Promote `session_transfer.delegation` from Early Access to general availability ([#1659](https://github.com/auth0/terraform-provider-auth0/pull/1659))

## v1.53.0

ENHANCEMENTS:
- `resource/auth0_organization` – Add support for the `third_party_client_access` attribute to control whether an organization can be used in user flows with third-party clients (`allow` or `block`, defaults to `block`) ([#1643](https://github.com/auth0/terraform-provider-auth0/pull/1643))

BUG FIXES:
- `resource/auth0_client_grant` – Respect `subject_type` when adopting an existing grant, so two grants targeting the same client and audience with different `subject_type` values are no longer collapsed onto a single grant ([#1534](https://github.com/auth0/terraform-provider-auth0/pull/1534))

NOTES:
- `resource/auth0_tenant` – Clarify in the schema descriptions that the Auth0 Dashboard toggles for `enable_public_signup_user_exists_error` and `no_disclose_enterprise_connections` display the inverse of the raw API flag value managed by Terraform ([#1647](https://github.com/auth0/terraform-provider-auth0/pull/1647))

## v1.52.0

FEATURES:
- `resource/auth0_rate_limit_policy` – Add support for managing per-application rate limit policies, with `allow`, `block`, `log`, and `redirect` action blocks (EA only) ([#1597](https://github.com/auth0/terraform-provider-auth0/pull/1597))
- `data-source/auth0_rate_limit_policy` – Add support for retrieving per-application rate limit policies (EA only) ([#1597](https://github.com/auth0/terraform-provider-auth0/pull/1597))
- `data-source/auth0_rate_limit_policies` – Add support for retrieving all per-application rate limit policies (EA only) ([#1597](https://github.com/auth0/terraform-provider-auth0/pull/1597))

ENHANCEMENTS:
- `resource/auth0_action` – Add support for write-only `secrets_wo` and `secrets_wo_version` attributes for managing action secrets without persisting values in state; updates are triggered by incrementing the version ([#1541](https://github.com/auth0/terraform-provider-auth0/pull/1541))
- `resource/auth0_tenant` – Add support for `{organization.metadata.public_*}` placeholder syntax in `login_uri`, while maintaining HTTPS-only URL validation ([#1575](https://github.com/auth0/terraform-provider-auth0/pull/1575))

BUG FIXES:
- `resource/auth0_client_grant` – Fix validator incorrectly rejecting `scopes = []` alongside `allow_all_scopes = true`, which caused `terraform plan -generate-config-out` to generate an immediately invalid configuration ([#1623](https://github.com/auth0/terraform-provider-auth0/pull/1623))
- `resource/auth0_client_credentials` – Implement interleaved rotation strategy for `private_key_jwt` credentials to avoid exceeding the tenant credential limit; improve error handling for partial failures ([#1636](https://github.com/auth0/terraform-provider-auth0/pull/1636))
- `resource/auth0_connection` – Prevent state drift for `api_behavior` and `signup_behavior` when the Auth0 API omits these fields from the password authentication method ([#1630](https://github.com/auth0/terraform-provider-auth0/pull/1630))
- `resource/auth0_email_template` – Send only modified fields on update (PATCH), preserving out-of-band changes and respecting `lifecycle ignore_changes` directives ([#1612](https://github.com/auth0/terraform-provider-auth0/pull/1612))
- `resource/auth0_connection` – Prevent sending empty `precedence` arrays to the API, which caused 400 errors when no precedence values were configured ([#1637](https://github.com/auth0/terraform-provider-auth0/pull/1637))
- `resource/auth0_connection` – Fix `options` to only send the `unique` property from email attributes during POST calls ([#1639](https://github.com/auth0/terraform-provider-auth0/pull/1639))
- `resource/auth0_tenant` – Fix `default_redirection_uri` to be a nullable, non-computed field; setting it to `""` will now clear the value on the remote tenant ([#1634](https://github.com/auth0/terraform-provider-auth0/pull/1634))

## v1.51.0

ENHANCEMENTS:
- `resource/auth0_connection` – Add `id_token_session_expiry_supported` field to OIDC and Okta connection options, enabling IPSIE session expiry claim support ([#1628](https://github.com/auth0/terraform-provider-auth0/pull/1628))
- `resource/auth0_client` – Add support for configuring `session_transfer.delegation` (`allow_delegated_access`, `enforce_device_binding`) for Custom Token Exchange and impersonation via Session Transfer (EA only) ([#1618](https://github.com/auth0/terraform-provider-auth0/pull/1618))
- `resource/auth0_client` – Add support for configuring `fedcm_login` to enable Google One Tap (FedCM) sign-in on the New Universal Login page (EA only) ([#1617](https://github.com/auth0/terraform-provider-auth0/pull/1617))
- `resource/auth0_connection` – Add support for configuring `type` and `send_back_channel_nonce` options for Okta Workforce connections ([#1615](https://github.com/auth0/terraform-provider-auth0/pull/1615))
- `resource/auth0_client_credentials` – Add support for a write-only `client_secret` via `client_secret_wo` and `client_secret_wo_version` ([#1613](https://github.com/auth0/terraform-provider-auth0/pull/1613))
- `resource/auth0_resource_server` – Add support for configuring `allow_online_access` and `allow_online_access_with_ephemeral_sessions` for Online Refresh Tokens (EA only) ([#1576](https://github.com/auth0/terraform-provider-auth0/pull/1576))

BUG FIXES:
- `resource/auth0_action` – Increase the HTTP timeout to 6 minutes to avoid timeouts on slow action builds ([#1616](https://github.com/auth0/terraform-provider-auth0/pull/1616))
- `resource/auth0_action` – Add explicit handling for action-module dependency during code updates ([#1631](https://github.com/auth0/terraform-provider-auth0/pull/1631))

## v1.50.0

ENHANCEMENTS:
- `resource/auth0_client` – Add support for configuring `invitation_landing_client_id` in the My Organization API ([#1609](https://github.com/auth0/terraform-provider-auth0/pull/1609))
- `resource/auth0_client_credentials` – Add support for the PKCS#1 (`RSA PUBLIC KEY`) public key format when computing JWK thumbprints ([#1608](https://github.com/auth0/terraform-provider-auth0/pull/1608))

BUG FIXES:
- `resource/auth0_connection` – Prevent state drift for `api_behavior` and `signup_behavior` in the password authentication method when the Auth0 API omits these fields, returning server-side defaults ([#1621](https://github.com/auth0/terraform-provider-auth0/pull/1621))

## v1.49.0

ENHANCEMENTS:
- `resource/auth0_event_stream` – Add support for `custom_header` webhook authorization method, with `header_key`, `header_value`, `header_value_wo`, and `header_value_wo_version` fields ([#1600](https://github.com/auth0/terraform-provider-auth0/pull/1600))
- `resource/auth0_log_stream` – Add support for a write-only Datadog API key via `datadog_api_key_wo` and `datadog_api_key_wo_version` ([#1601](https://github.com/auth0/terraform-provider-auth0/pull/1601))

BUG FIXES:
- `resource/auth0_action` – Fix `409 Conflict` race condition between action deploy and trigger binding by adding a create timeout and deployment wait logic ([#1590](https://github.com/auth0/terraform-provider-auth0/pull/1590))
- `resource/auth0_tenant` – Prevent state drift for fields with server-side defaults (`session_lifetime`, `idle_session_lifetime`, `ephemeral_session_lifetime`, `idle_ephemeral_session_lifetime`, `enable_pipeline2`, `enable_client_connections`, and `disable_management_api_sms_obfuscation`) ([#1587](https://github.com/auth0/terraform-provider-auth0/pull/1587))
- `resource/auth0_connection` – Handle empty `id_token_signed_response_algs` as unset for OIDC and Okta connections ([#1598](https://github.com/auth0/terraform-provider-auth0/pull/1598))

NOTES:
- `resource/auth0_guardian` – Deprecate the `provider` attribute and `options` block within the `phone` block in favor of the `auth0_phone_provider` resource (Unified Phone Experience) ([#1596](https://github.com/auth0/terraform-provider-auth0/pull/1596))
- `resource/auth0_trigger_action` / `resource/auth0_trigger_actions` – Document newly supported trigger types (`password-reset-post-challenge`, `custom-email-provider`, `custom-phone-provider`, `login-post-identifier`, and `signup-post-identifier`) ([#1605](https://github.com/auth0/terraform-provider-auth0/pull/1605))
- `resource/auth0_attack_protection` – Update description for `bot_detection_level` ([#1595](https://github.com/auth0/terraform-provider-auth0/pull/1595))

## v1.48.0

FEATURES:
- `data-source/auth0_user_connected_accounts` – Add support for retrieving connection accounts for a user ([#1589](https://github.com/auth0/terraform-provider-auth0/pull/1589))

ENHANCEMENTS:

- `resource/auth0_self_service_profile_custom_text` – Add validation for `language` and `page` attributes ([#1585](https://github.com/auth0/terraform-provider-auth0/pull/1585))
- `resource/auth0_connection` – Add support to configure `destination_url` and `recipient_url` under connection options ([#1591](https://github.com/auth0/terraform-provider-auth0/pull/1591))
- `resource/auth0_connection` – Add support for `ES384` and `ES512` as `dpop_signing_alg` ([#1584](https://github.com/auth0/terraform-provider-auth0/pull/1584))
- `resource/auth0_client` – Improve handling for defaults on SAML addons ([#1497](https://github.com/auth0/terraform-provider-auth0/pull/1497))

## v1.47.0

ENHANCEMENTS:
- `resource/auth0_network_acl` – Add support for configuring `hostnames`, `connecting_ipv4_cidrs` and `connecting_ipv6_cidrs` ([#1581](https://github.com/auth0/terraform-provider-auth0/pull/1581))
- `data-source/auth0_network_acl` – Add support for retrieving `hostnames`, `connecting_ipv4_cidrs` and `connecting_ipv6_cidrs` ([#1581](https://github.com/auth0/terraform-provider-auth0/pull/1581))
- `resource/auth0_client_credentials` – `private_key_jwt` credentials now use an unordered set instead of an ordered list, preventing unnecessary resource recreation when removing or reordering credentials. Adding, removing, or rotating individual credentials no longer destroys the entire resource — only the affected credential is created/deleted. Updating `expires_at` on an existing credential is now handled via in-place PATCH (when `parse_expiry_from_cert` is not enabled). ([#1570](https://github.com/auth0/terraform-provider-auth0/pull/1570))
- `resource/auth0_connection` – Add support for configuring `federated_connections_access_tokens` for OIDC connections ([#1582](https://github.com/auth0/terraform-provider-auth0/pull/1582))
- `data-source/auth0_connection` – Add opt-out option `skip_enabled_clients` to avoid over-fetching of sub-resource data ([#1521](https://github.com/auth0/terraform-provider-auth0/pull/1521))
- `data-source/auth0_role` – Add opt-out options `skip_permissions` and `skip_users` to avoid over-fetching of sub-resource data ([#1521](https://github.com/auth0/terraform-provider-auth0/pull/1521))
- `data-source/auth0_organization` – Add opt-out options `skip_client_grants`, `skip_connections` and `skip_members` to avoid over-fetching of sub-resource data ([#1521](https://github.com/auth0/terraform-provider-auth0/pull/1521))
- `data-source/auth0_user` – Add opt-out options `skip_permissions` and `skip_roles` to avoid over-fetching of sub-resource data ([#1521](https://github.com/auth0/terraform-provider-auth0/pull/1521))

NOTES:
- `resource/auth0_client_credentials` – State schema upgraded from v0 to v1 for `private_key_jwt` credentials (TypeList → TypeSet). Existing state will be migrated automatically on the next `terraform plan` or `terraform apply`.

## v1.46.0

FEATURES:

- `resource/auth0_event_stream` – Add support for configuring `status` field with `enabled`/`disabled` options ([#1568](https://github.com/auth0/terraform-provider-auth0/pull/1568))
- `resource/auth0_client` – Add support for configuring `third_party_security_mode` and `redirection_policy` ([#1555](https://github.com/auth0/terraform-provider-auth0/pull/1555))
- `resource/auth0_client_grant` – Add support for configuring `default_for` to specify default grants for third-party clients ([#1555](https://github.com/auth0/terraform-provider-auth0/pull/1555))
- `resource/auth0_tenant` – Add support for configuring `dynamic_client_registration_security_mode` ([#1555](https://github.com/auth0/terraform-provider-auth0/pull/1555))
- `resource/auth0_connection` – Add write support for `token_endpoint_jwtca_aud_format` for OIDC and Okta connections ([#1557](https://github.com/auth0/terraform-provider-auth0/pull/1557))
- `resource/auth0_connection_directory` – Add support for configuring `synchronize_groups` for Inbound Groups Directory Provisioning in Google Workspaces (EA Only) ([#1561](https://github.com/auth0/terraform-provider-auth0/pull/1561))
- `resource/auth0_connection_directory_synchronized_groups` – Add support for managing synchronized Google Workspace group IDs via directory provisioning (EA Only) ([#1561](https://github.com/auth0/terraform-provider-auth0/pull/1561))
- `data-source/auth0_connection_directory_synchronized_groups` – Add support for retrieving synchronized group IDs for a connection's directory provisioning (EA Only) ([#1561](https://github.com/auth0/terraform-provider-auth0/pull/1561))
- `resource/auth0_connection` – Add support for configuring `api_enable_groups` for Google Workspace connections (EA Only) ([#1561](https://github.com/auth0/terraform-provider-auth0/pull/1561))

BUG FIXES:
- `resource/auth0_resource_server` – Fix missing expand for `name` field ([#1566](https://github.com/auth0/terraform-provider-auth0/pull/1566))
- `resource/auth0_tenant` – Fix default values for `ephemeral_session_lifetime`, `idle_ephemeral_session_lifetime`, `enable_pipeline2`, and `disable_management_api_sms_obfuscation` to align with API docs ([#1569](https://github.com/auth0/terraform-provider-auth0/pull/1569))

## v1.45.0

FEATURES:
- `resource/auth0_resource_server` – Add support for Authentication Assurance (ACR) configuration (EA Only) ([#1545](https://github.com/auth0/terraform-provider-auth0/pull/1545))
- `data-source/auth0_resource_server` – Expose Authentication Assurance (ACR) fields ([#1545](https://github.com/auth0/terraform-provider-auth0/pull/1545))
- `resource/auth0_event_stream` – Add support for `action` destination type with `action_configuration`  from event streams ([#1501](https://github.com/auth0/terraform-provider-auth0/pull/1501))
- `data-source/auth0_event_stream` – Expose `action_configuration` for action-type event streams ([#1501](https://github.com/auth0/terraform-provider-auth0/pull/1501))
- `resource/auth0_connection` – Add support for the new unified `password_options` for `auth0` strategy connections ([#1544](https://github.com/auth0/terraform-provider-auth0/pull/1544))
- `data-source/auth0_connection` – Expose `password_options` as read block  ([#1544](https://github.com/auth0/terraform-provider-auth0/pull/1544))
- `resource/auth0_connection` – Add support for configuring `id_token_signed_response_algs` and `token_endpoint_jwtca_aud_format` ([#1553](https://github.com/auth0/terraform-provider-auth0/pull/1553))
- `data-source/auth0_connection` – Expose `id_token_signed_response_algs` and `token_endpoint_jwtca_aud_format` as read only properties ([#1553](https://github.com/auth0/terraform-provider-auth0/pull/1553))

## v1.44.0

FEATURES:
- `resource/auth0_client_cimd` – Add support for managing Client ID Metadata Document (CIMD) client registrations ([#1525](https://github.com/auth0/terraform-provider-auth0/pull/1525))
- `resource/auth0_client` – Add support for configuring dedicated CIMD fields ([#1525](https://github.com/auth0/terraform-provider-auth0/pull/1525))
- `resource/auth0_client` – Add support for configuring `my_organization_configuration` ([#1518](https://github.com/auth0/terraform-provider-auth0/pull/1518))
- `resource/auth0_client` – Add support for the new `on_behalf_of_token_exchange` value on `token_exchange.allow_any_profile_of_type` ([#1535](https://github.com/auth0/terraform-provider-auth0/pull/1535))
- `resource/auth0_tenant` – Add support for configuring `client_id_metadata_document_supported` and `resource_parameter_profile` ([#1525](https://github.com/auth0/terraform-provider-auth0/pull/1525))
- `data-source/auth0_client` – Add support for retrieving CIMD fields ([#1525](https://github.com/auth0/terraform-provider-auth0/pull/1525))
- `data-source/auth0_clients` – Add support for filtering by `external_client_id` for CIMD clients ([#1525](https://github.com/auth0/terraform-provider-auth0/pull/1525))

ENHANCEMENTS:
- `resource/auth0_organization_connection` – Migrate to the new Organization Connections endpoints in `go-auth0/v2` ([#1539](https://github.com/auth0/terraform-provider-auth0/pull/1539))
- `resource/auth0_organization_connections` – Migrate to the new Organization Connections endpoints in `go-auth0/v2` ([#1539](https://github.com/auth0/terraform-provider-auth0/pull/1539))
- `data-source/auth0_organization` – Expose `organization_connection_name` and `organization_access_level` for enabled connections ([#1539](https://github.com/auth0/terraform-provider-auth0/pull/1539))

## v1.43.0

FEATURES:
- `resource/auth0_custom_domain_default` – Add support for setting the tenant's default custom domain ([#1512](https://github.com/auth0/terraform-provider-auth0/pull/1512))
- `resource/auth0_custom_domain` – Add computed `is_default` attribute to custom domain resources and data sources ([#1512](https://github.com/auth0/terraform-provider-auth0/pull/1512))

BUG FIXES:
- `resource/auth0_action_module` – Fix provider crash when creating action modules with secrets missing `name` or `value` by marking both fields as required ([#1524](https://github.com/auth0/terraform-provider-auth0/pull/1524))

NOTES:
- `data-source/auth0_custom_domains` – Fix example documentation to use `query` instead of `q` ([#1523](https://github.com/auth0/terraform-provider-auth0/pull/1523))
- Fix debug logging not being applied to management API clients by reordering SDK option calls ([#1526](https://github.com/auth0/terraform-provider-auth0/pull/1526))

## v1.42.0

FEATURES:
- `resource/auth0_prompt_screen_partials` – Add `passkeys` into list of supported prompts for partials ([#1504](https://github.com/auth0/terraform-provider-auth0/pull/1504))
- `resource/auth0_connection` – Add support for configuring `dpop_signing_alg` for Okta and OIDC connections ([#1516](https://github.com/auth0/terraform-provider-auth0/pull/1516))

BUG FIXES:
- `resource/auth0_tenant` – Introduce default value for `enable_client_connections` flag  ([#1515](https://github.com/auth0/terraform-provider-auth0/pull/1515))

## v1.41.0

FEATURES:
- `resource/auth0_connection` – Add support for configuring api_behavior and signup_behavior under options.password.authentication_methods (EA Only) ([#1494](https://github.com/auth0/terraform-provider-auth0/pull/1494))
- `resource/auth0_tenant` – Add support for configuring `phone_consolidated_experience` (Unified Phone Experience flag) ([#1495](https://github.com/auth0/terraform-provider-auth0/pull/1495))
- `resource/auth0_resource_server` – Add support for configuring required_for in DPoP configuration (GA) ([#1487](https://github.com/auth0/terraform-provider-auth0/pull/1487))

BUG FIXES:
- `resource/auth0_client` – Support empty arrays for `async_approval_notification_channels` and `organization_discovery_methods` ([#1493](https://github.com/auth0/terraform-provider-auth0/pull/1493))

## v1.40.0

FEATURES:
- `resource/auth0_action_module` – Add support for creating and managing Auth0 Action Modules with `publish` flag to publish module versions ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `data-source/auth0_action_module` – Add support for retrieving Auth0 Action Modules by ID ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `data-source/auth0_action_module_versions` – Add support for retrieving all published versions of an Auth0 Action Module ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `data-source/auth0_action_module_version` – Add support for retrieving a specific version of an Auth0 Action Module ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `data-source/auth0_action_module_actions` – Add support for retrieving all actions that are using a specific Auth0 Action Module ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `resource/auth0_tenant` – Add support for configuring `ephemeral_session_lifetime` and `idle_ephemeral_session_lifetime` fields ([#1483](https://github.com/auth0/terraform-provider-auth0/pull/1483))
- `resource/auth0_supplemental_signals` – Add support for managing Supplemental Signals Configuration (e.g., akamai_enabled) ([#1481](https://github.com/auth0/terraform-provider-auth0/pull/1481))
- `resource/auth0_self_service_profile` – Add support for new SAML strategies: `auth0-samlp` and `okta-samlp` ([#1479](https://github.com/auth0/terraform-provider-auth0/pull/1479)) 

ENHANCEMENTS:
- `resource/auth0_action` – Add support for configuring `modules` to reference Action Modules from within Actions ([#1472](https://github.com/auth0/terraform-provider-auth0/pull/1472))
- `resource/auth0_connection` – Add support for configuring `send_back_channel_nonce` for OIDC back-channel connections ([#1482](https://github.com/auth0/terraform-provider-auth0/pull/1482))
- `resource/auth0_connection` – Add support for `use_oauth_spec_scope` to control OAuth2 scope formatting when communicating with identity providers ([#1480](https://github.com/auth0/terraform-provider-auth0/pull/1480))

## v1.39.1

BUG FIXES:
- `resource/auth0_attack_protection` – Improve CAPTCHA provider validation to allow imports with null sensitive fields while still enforcing checks on create/update ([#1468](https://github.com/auth0/terraform-provider-auth0/pull/1468))
- `resource/auth0_client_grant` – Make `allow_all_scopes` nullable so it's omitted from API requests when not explicitly set, and fix transitions to specific scopes ([#1471](https://github.com/auth0/terraform-provider-auth0/pull/1471))
- `resource/auth0_user_attribute_profile` – Remove redundant `MinItems` constraint from SAML mappings to fix Terraform generation errors ([#1461](https://github.com/auth0/terraform-provider-auth0/pull/1461))

NOTES:
- `resource/auth0_client` – Update `grant_types` documentation to include Auth0 extension grants ([#1470](https://github.com/auth0/terraform-provider-auth0/pull/1470))

## v1.39.0

FEATURES:
- `resource/auth0_organization_discovery_domain` – Add support for configuring `use_for_organization_discovery` (EA Only) ([#1459](https://github.com/auth0/terraform-provider-auth0/pull/1459))
- `resource/auth0_organization_discovery_domains` – Add support for configuring `use_for_organization_discovery` (EA Only) ([#1459](https://github.com/auth0/terraform-provider-auth0/pull/1459))
- `resource/auth0_connection` – Add native support for configuring Universal Password Hashing via the `custom_password_hash` option block (EA Only) ([#1458](https://github.com/auth0/terraform-provider-auth0/pull/1458))
- `resource/auth0_custom_domain` – Add support for configuring `relying_party_identifier` (EA Only) ([#1455](https://github.com/auth0/terraform-provider-auth0/pull/1455))
- `resource/auth0_event_streams` – Add WriteOnly support for Sensitive fields like Token/Password  ([#1436](https://github.com/auth0/terraform-provider-auth0/pull/1436))
- `resource/auth0_client_grant` – Add support for configuring `allow_all_scopes` (EA Only) ([#1452](https://github.com/auth0/terraform-provider-auth0/pull/1452))
- `resource/auth0_connection` – Add support for configuring SMS and EMAIL passwordless authentication methods for database connections (EA Only) ([#1453](https://github.com/auth0/terraform-provider-auth0/pull/1453))
- `resource/auth0_connection` – Add support for configuring `email` field for options ([#1453](https://github.com/auth0/terraform-provider-auth0/pull/1453))

ENHANCEMENTS:
- `resource/auth0_prompt_screen_renderer`: Added support for `ScreenPreLoginOrganizationPicker` ([#1459](https://github.com/auth0/terraform-provider-auth0/pull/1459))
- `resource/auth0_client` – Add support for configuring `backchannel_logout_session_metadata` ([#1454](https://github.com/auth0/terraform-provider-auth0/pull/1454))

BUG FIXES:
- `resource/auth0_client` – Allow setting `organization_discovery_methods` as null ([#1451](https://github.com/auth0/terraform-provider-auth0/pull/1451))
- `resource/auth0_client` – Allow setting `token_exchange` as null ([#1460](https://github.com/auth0/terraform-provider-auth0/pull/1460))

## v1.38.0

ENHANCEMENTS:
- `resource/auth0_log_stream` – Add support for `eu-central-2` as a valid AWS region  ([#1444](https://github.com/auth0/terraform-provider-auth0/pull/1444))

BUG FIXES:
- `resource/auth0_client` – Update schema defaults to set `enforce_cascade_revocation` and `enforce_online_refresh_tokens` to true ([#1446](https://github.com/auth0/terraform-provider-auth0/pull/1446))

## v1.37.0

FEATURES:
- `resource/auth0_connection_directory` – Add support for creating and managing Directory Provisioning configurations for Google Workspace connections ([#1440](https://github.com/auth0/terraform-provider-auth0/pull/1440))
- `data-source/auth0_connection_directory` – Add support for retrieving Directory Provisioning configurations by connection ID ([#1440](https://github.com/auth0/terraform-provider-auth0/pull/1440))
- `data-source/auth0_connection_directory_default_mapping` – Add support for retrieving default Directory Provisioning attribute mappings ([#1440](https://github.com/auth0/terraform-provider-auth0/pull/1440))
- `resource/auth0_branding_phone_notification_template` – Add support for creating and managing Branding Phone Notification Templates ([#1430](https://github.com/auth0/terraform-provider-auth0/pull/1430))
- `data-source/auth0_branding_phone_notification_template` – Add support for retrieving Branding Phone Notification Templates ([#1430](https://github.com/auth0/terraform-provider-auth0/pull/1430))

BUG FIXES:
- `resource/auth0_connection_scim_token` – Read SCIM token from schema and correctly persist it in state  ([#1425](https://github.com/auth0/terraform-provider-auth0/pull/1425))
- Remove unnecessary nullable attribute patch during Create ([#1434](https://github.com/auth0/terraform-provider-auth0/pull/1434))

## v1.36.0

FEATURES:
- `resource/auth0_connection_profile` – Add support for creating and managing Auth0 Connection Profiles ([#1414](https://github.com/auth0/terraform-provider-auth0/pull/1414))
- `data-source/auth0_connection_profile` – Add support for retrieving Auth0 Connection Profiles ([#1414](https://github.com/auth0/terraform-provider-auth0/pull/1414))
- `resource/auth0_client` – Add support for configuring Express Configuration Client ([#1414](https://github.com/auth0/terraform-provider-auth0/pull/1414))
- `resource/auth0_client_grant` – Add support for the new is_system property ([#1414](https://github.com/auth0/terraform-provider-auth0/pull/1414))
- `resource/auth0_resource_server` – Add support for the new is_system property ([#1414](https://github.com/auth0/terraform-provider-auth0/pull/1414))

ENHANCEMENTS:
- `resource/auth0_network_acl` – Add support for new `dynamic_client_registration` scope ([#1413](https://github.com/auth0/terraform-provider-auth0/pull/1413))

## v1.35.0

FEATURES:
- `data-source/auth0_custom_domains` – Add support for retrieving multiple Auth0 Custom Domains and support lucene query ([#1389](https://github.com/auth0/terraform-provider-auth0/pull/1389))

ENHANCEMENTS:
- Fallback to access token from config.json when Keyring is not supported ([#1381](https://github.com/auth0/terraform-provider-auth0/pull/1381))

BUG FIXES:
- `resource/auth0_email_provider` – Prevent credentials reset when updating other independent fields ([#1411](https://github.com/auth0/terraform-provider-auth0/pull/1411))
- `resource/auth0_attack_protection` - Temporarily handle 403 errors for tenants where the Bot Detection API rollout is pending ([#1410](https://github.com/auth0/terraform-provider-auth0/pull/1410))


## v1.34.0

FEATURES:
- `resource/auth0_connection_scim_token` - Add support for creating and managing SCIM bearer tokens for enterprise connections ([#1399](https://github.com/auth0/terraform-provider-auth0/pull/1399))
- `resource/auth0_attack_protection` - Add support for configuring `bot_detection` and `captcha` settings ([#1398](https://github.com/auth0/terraform-provider-auth0/pull/1398))
- `resource/auth0_client` - Add support for configuring `async_approval_notification_channels` to manage CIBA notification channels ([#1397](https://github.com/auth0/terraform-provider-auth0/pull/1397))

BUG FIXES:
- `resource/auth0_resource_server` -  Add support for configuring `subject_type_authorization.user` for Management API resource server ([#1404](https://github.com/auth0/terraform-provider-auth0/pull/1404))

## v1.33.0

FEATURES:

- `resource/auth0_connection` - Add support for managing OAuth1 Connections ([#1394](https://github.com/auth0/terraform-provider-auth0/pull/1394))
- `data-source/auth0_client_grants` - Add support for retrieving Auth0 Client Grants ([#1393](https://github.com/auth0/terraform-provider-auth0/pull/1393))
- `resource/auth0_organization_discovery_domain` - Add support for managing a single Organization Discovery Domain ([#1375](https://github.com/auth0/terraform-provider-auth0/pull/1375))
- `resource/auth0_organization_discovery_domains` - Add support for managing multiple Organization Discovery Domains ([#1375](https://github.com/auth0/terraform-provider-auth0/pull/1375))
- `resource/auth0_client` - Add support for configuring `organization_discovery_methods` ([#1375](https://github.com/auth0/terraform-provider-auth0/pull/1375))

BUG FIXES:
- `resource/auth0_client` - Allow setting `skip_non_verifiable_callback_uri_confirmation_prompt` attribute as null ([#1379](https://github.com/auth0/terraform-provider-auth0/pull/1379))

## v1.32.0

FEATURES:
- `resource/auth0_connection`: Add support for configuring `authentication` and `connected_accounts` settings ([#1360](https://github.com/auth0/terraform-provider-auth0/pull/1360))

## v1.31.0

FEATURES:
- `resource/auth0_user_attribute_profile` - Add support for managing User Attribute Profiles ([#1373](https://github.com/auth0/terraform-provider-auth0/pull/1373))
- `data-source/auth0_user_attribute_profile`: Add support for retrieving a specific Auth0 User Attribute Profile ([#1373](https://github.com/auth0/terraform-provider-auth0/pull/1373))
- `resource/auth0_self_service_profile` - Add support for configuring `user_attribute_profile_id` ([#1373](https://github.com/auth0/terraform-provider-auth0/pull/1373))
- `data-source/auth0_outbound_ips`: Add support for retrieving Auth0 Outbound IP ranges ([#1349](https://github.com/auth0/terraform-provider-auth0/pull/1349))
- `resource/auth0_client` - Add support for configuring `skip_non_verifiable_callback_uri_confirmation_prompt`  ([#1371](https://github.com/auth0/terraform-provider-auth0/pull/1371))
- `resource/auth0_tenant` - Add support for configuring `skip_non_verifiable_callback_uri_confirmation_prompt` ([#1371](https://github.com/auth0/terraform-provider-auth0/pull/1371))
- `resource/auth0_connection` - Add support for configuring `unique` field to support multiple accounts with the same email ([#1359](https://github.com/auth0/terraform-provider-auth0/pull/1359))

BUG FIXES:
- `resource/auth0_self_service_profile`: Fixed issue with resource import ([#1363](https://github.com/auth0/terraform-provider-auth0/pull/1363/files))

## v1.30.0

FEATURES:
- `resource/auth0_resource_server` - Add support for managing token vault ([#1355](https://github.com/auth0/terraform-provider-auth0/pull/1355))
- `resource/auth0_client` - Add support for managing token vault ([#1355](https://github.com/auth0/terraform-provider-auth0/pull/1355))

BUG FIXES:
- `resource/auth0_client` - Added missing fields in schema `enforce_online_refresh_tokens` and `enforce_cascade_revocation` ([#1358](https://github.com/auth0/terraform-provider-auth0/pull/1358))

## v1.29.0

FEATURES:
- `resource/auth0_event_stream` - Add support for managing Event Streams ([#1314](https://github.com/auth0/terraform-provider-auth0/pull/1314))
- `data-source/auth0_event_stream` - Add support for retrieving Event Streams ([#1314](https://github.com/auth0/terraform-provider-auth0/pull/1314))
- `resource/auth0_email_template` - Add new template option `async_approval` ([#1334](https://github.com/auth0/terraform-provider-auth0/pull/1334))

ENHANCEMENTS:
- `resource/auth0_log_stream` : Add support for configuring `startFrom` ([#1348](https://github.com/auth0/terraform-provider-auth0/pull/1348))

BUG FIXES:
- `data-source/auth0_connection` - Add support for pagination to retrieve all clients associated with a connection ([#1344](https://github.com/auth0/terraform-provider-auth0/pull/1344))
- `resource/auth0_connection_client` - Add support for pagination to retrieve all clients associated with a connection ([#1344](https://github.com/auth0/terraform-provider-auth0/pull/1344))
- `resource/auth0_connection_clients` - Add support for pagination to retrieve all clients associated with a connection ([#1344](https://github.com/auth0/terraform-provider-auth0/pull/1344))
- `resource/auth0_client_grant` - Mark `subject_type` as Computed ([#1346](https://github.com/auth0/terraform-provider-auth0/pull/1346))

## v1.28.0

FEATURES:

- `resource/auth0_resource_server` - Add support for configuring `subject_type_authorization` settings ([#1342](https://github.com/auth0/terraform-provider-auth0/pull/1342))
- `resource/auth0_client_grant` - Add support for configuring `subject_type` and `authorization_details_types` settings ([#1342](https://github.com/auth0/terraform-provider-auth0/pull/1342))

## v1.27.0

FEATURES:

- `resource/auth0_risk_assessments` - Add support for configuring risk-assessments settings ([#1331](https://github.com/auth0/terraform-provider-auth0/pull/1331))
- `resource/auth0_risk_assessments_new_device` - Add support for configuring risk-assessments new-device settings ([#1331](https://github.com/auth0/terraform-provider-auth0/pull/1331))

## v1.26.0

FEATURES:

- `resourc v e/auth0_log_stream` - Add support for `pii_config` field ([#1315](https://github.com/auth0/terraform-provider-auth0/pull/1315))

## v1.25.0

FEATURES:

- `resource/auth0_resource_server` - Add DPoP support for proof-of-possession mechanism ([#1317](https://github.com/auth0/terraform-provider-auth0/pull/1317))

## v1.24.1

BUG FIXES:

- `resource/auth0_user` - Add support for passing `custom_domain_header` ([#1316](https://github.com/auth0/terraform-provider-auth0/pull/1316))
- `data_source/auth0_user` - Add support for passing `custom_domain_header` ([#1316](https://github.com/auth0/terraform-provider-auth0/pull/1316))
- Add support to globally configure `custom_domain_header` ([#1316](https://github.com/auth0/terraform-provider-auth0/pull/1316))

## v1.24.0

ENHANCEMENTS:

- `resource/auth0_custom_domain`- Add support for Multiple Custom Domains ([#1258](https://github.com/auth0/terraform-provider-auth0/pull/1258))
- `data_source/auth0_custom_domain` - Add support to retrieve custom domain based on `custom_domain_id` ([#1258](https://github.com/auth0/terraform-provider-auth0/pull/1258))

BUG FIXES:

- `resource/auth0_phone_provider` - Updated constrains on `configuration` fields ([#1308](https://github.com/auth0/terraform-provider-auth0/pull/1308))
- `resource/auth0_log_stream` - Marked `filters` as a computed field ([#1307](https://github.com/auth0/terraform-provider-auth0/pull/1307))

## v1.23.1

ENHANCEMENTS:

- `resource/auth0_prompt_screen_renderer` Add support `filters` and `use_page_template` fields in screen renderer schema. ([#1303](https://github.com/auth0/terraform-provider-auth0/pull/1303))

BUG FIXES:

- `resource/auth0_connection_clients`: Enabled proper handling when removing connection Clients ([#1304](https://github.com/auth0/terraform-provider-auth0/pull/1304))

## v1.23.0

FEATURES:

- Add support for private key JWT authentication ([#1280](https://github.com/auth0/terraform-provider-auth0/pull/1280))

ENHANCEMENTS:

- `resource/auth0_prompt_screen_renderer` : Add support for new screens in Advanced Customization for Universal Login ([#1292](https://github.com/auth0/terraform-provider-auth0/pull/1292))
- `resource/auth0_prompt_custom_text` : Add support for new screens ([#1289](https://github.com/auth0/terraform-provider-auth0/pull/1289))

## v1.22.0

FEATURES:

- `resource/auth0_connection_keys`: Add support for key rotation for Okta/OIDC connections ([#1281](https://github.com/auth0/terraform-provider-auth0/pull/1281))
- `data-source/auth0_connection_keys`: Add support to retrieve list of signing keys for a Okta/OIDC connection ([#1281](https://github.com/auth0/terraform-provider-auth0/pull/1281))

ENHANCEMENTS:

- `resource/auth0_connection_client`: Updated to use `UpdateEnabledClients` endpoint while the user experience remains unchanged ([#1272](https://github.com/auth0/terraform-provider-auth0/pull/1272))
- `resource/auth0_connection_clients`: Updated to use `ReadEnabledClients` endpoint while the user experience remains unchanged ([#1272](https://github.com/auth0/terraform-provider-auth0/pull/1272))

BUG FIXES:

- `resource/auth0_client`: Add feasibility to set `cross_origin_loc` and `addons` as null ([#1261](https://github.com/auth0/terraform-provider-auth0/pull/1261))

## v1.21.0

FEATURES:

- `resource/auth0_client`: Add support limit M2M usage ([#1239](https://github.com/auth0/terraform-provider-auth0/pull/1239))
- `resource/auth0_organization`: Add support limit M2M usage ([#1239](https://github.com/auth0/terraform-provider-auth0/pull/1239))
- `resource/auth0_tenant`: Add support limit M2M usage ([#1239](https://github.com/auth0/terraform-provider-auth0/pull/1239))

## v1.20.1

BUG FIXES:

- `resource/auth0_prompt_screen_renderer`: Remove unreleased screens for ACUL ([#1257](https://github.com/auth0/terraform-provider-auth0/pull/1257))

## v1.20.0

FEATURES:

- `resource/auth0_client`: Add support for the `flexible_mappings` field to handle complex key structures (e.g., slice-based keys) ([#1253](https://github.com/auth0/terraform-provider-auth0/pull/1253/))
- `resource/auth0_client`: Add support to configure `allow_refresh_token` in `session_transfer` ([#1246](https://github.com/auth0/terraform-provider-auth0/pull/1246/))
- Add support for Auth0 CLI-based authentication via the `cli_login` flag ([#1242](https://github.com/auth0/terraform-provider-auth0/pull/1242/))

ENHANCEMENTS:

- `resource/auth0_prompt_screen_renderer`: Add support for 21 new screens ([#1249](https://github.com/auth0/terraform-provider-auth0/pull/1249/))

BUG FIXES:

- `resource/auth0_client`: Update `custom_headers` to a set of objects (maps with `header`/`value` keys) for improved field validation and item order preservation ([#1253](https://github.com/auth0/terraform-provider-auth0/pull/1253/))
- `resource/auth0_resource_server_scopes`: Fix noisy plan on the `description` field ([#1253](https://github.com/auth0/terraform-provider-auth0/pull/1253/))
- `resource/auth0_log_stream`: Fix noisy plan caused by sensitive required fields ([#1240](https://github.com/auth0/terraform-provider-auth0/pull/1240/))

## v1.19.1

BUG FIXES:

- `resource/auth0_client`: Handle null on `session_transfer` and `policies` in refresh_token ([#1237](https://github.com/auth0/terraform-provider-auth0/pull/1237/))

## v1.19.0

FEATURES:

- `resource/auth0_client`: Support Native to Web SSO (`EA` Release)([#1231](https://github.com/auth0/terraform-provider-auth0/pull/1231/))
- `resource/auth0_client`: Add support to configure multi Multi-Resource Refresh Token via `policies` (`EA` Release) ([#1223](https://github.com/auth0/terraform-provider-auth0/pull/1223/))

ENHANCEMENTS:

- `resource/auth0_prompt_custom_text`: Add support for `email-identifier-challenge` prompt ([#1232](https://github.com/auth0/terraform-provider-auth0/pull/1232/))

BUG FIXES:

- `resource/auth0_connection`: Add support to set `realm_fallback` ([#1224](https://github.com/auth0/terraform-provider-auth0/pull/1224/))
- `resource/auth0_connection`: Add validation over `scopes` on Okta Connection ([#945](https://github.com/auth0/terraform-provider-auth0/pull/945/))

## v1.18.0

ENHANCEMENTS:

- `resource/auth0_prompt_screen_renderer`: Add support for 14 new screens ([#1226](https://github.com/auth0/terraform-provider-auth0/pull/1226/))
- Add support for dynamic credentials while configuring the provider ([#1172](https://github.com/auth0/terraform-provider-auth0/pull/1172/))

BUG FIXES:

- `resource/auth0_branding`: Allow setting `font_url` as null ([#1222](https://github.com/auth0/terraform-provider-auth0/pull/1222/))
- `resource/auth0_client`: Allow setting `encryption_key` as null ([#1221](https://github.com/auth0/terraform-provider-auth0/pull/1221/))

## v1.16.0

FEATURES:

- `resource/auth0_network_acl`: Add support for Tenant Network ACLs (`EA` Release) ([#1197](https://github.com/auth0/terraform-provider-auth0/pull/1197/))

ENHANCEMENTS:

- `resource/auth0_connection`: Add support for checkpoint pagination instead of offset pagination when listing existing connections ([#1215](https://github.com/auth0/terraform-provider-auth0/pull/1215/))
- `resource/auth0_prompt_screen_renderer`: Remove the screens consent and customized-consent from the supported ACUL ( `EA` Release) ([#1214](https://github.com/auth0/terraform-provider-auth0/pull/1214/))
- `resource/auth0_custom_domain`: Added validation on custom_domain to throw an appropriate error when no custom domain is configured. ([#1216](https://github.com/auth0/terraform-provider-auth0/pull/1216/))

## v1.15.0

ENHANCEMENTS:

- `resource/auth0_connection`: Add support to configure `custom_headers` attribute in Connection Options ([#917](https://github.com/auth0/terraform-provider-auth0/pull/917/))
- `resource/auth0_attack_protection`: Add support to configure `pre_change_password` attribute ([#1196](https://github.com/auth0/terraform-provider-auth0/pull/1196/))
- `resource/auth0_prompt_screen_renderer`: Add support for 12 new screens ([#1191](https://github.com/auth0/terraform-provider-auth0/pull/1191/))
- `resource/auth0_tenant`: Add support to set `rp_logout_end_session_endpoint_discovery` property ([#1192](https://github.com/auth0/terraform-provider-auth0/pull/1192/))
- `resource/auth0_tenant`: Add support to configure `error_page` attribute ([#1163](https://github.com/auth0/terraform-provider-auth0/pull/1163/))

## v1.14.0

FEATURES:

- `resource/auth0_phone_provider`: Add new resource for managing phone providers ([#1152](https://github.com/auth0/terraform-provider-auth0/pull/1152/))
- `data-source/auth0_phone_provider`: Add a data-source for retrieving phone providers ([#1152](https://github.com/auth0/terraform-provider-auth0/pull/1152/))
- `data-source/auth0_action`: Add a data-source for retrieving action via id/name ([#1139](https://github.com/auth0/terraform-provider-auth0/pull/1139/))

ENHANCEMENTS:

- `resource/auth0_trigger_actions`: Add `custom-phone-provider` and remove `custom-token-exchange` to list of supported triggers ([#1180](https://github.com/auth0/terraform-provider-auth0/pull/1180/))
- `resource/auth0_trigger_action`: Add `custom-phone-provider` and remove `custom-token-exchange` to list of supported triggers ([#1152](https://github.com/auth0/terraform-provider-auth0/pull/1152/))

## v1.13.1

FEATURES:

- `resource/auth0_prompt_screen_renderer`: Add support for new screens( `EA` Release) ([#1158](https://github.com/auth0/terraform-provider-auth0/pull/1158/))

## v1.13.0

ENHANCEMENTS:

- `resource/auth0_connection`: Add support to set `global_token_revocation_jwt_iss` and `global_token_revocation_jwt_sub` property for a connection. ([#1142](https://github.com/auth0/terraform-provider-auth0/pull/1142/))
- `data-source/auth0_user`: Add support to retrieve a user via lucene query ([#1141](https://github.com/auth0/terraform-provider-auth0/pull/1141/))
- `resource/auth0_prompt_partials`: Add support to set prompt as `customized-consent` ([#1151](https://github.com/auth0/terraform-provider-auth0/pull/1151/))
- `resource/auth0_prompt_screen_partial`: Add support to set `form_content` in insertion_points ([#1151](https://github.com/auth0/terraform-provider-auth0/pull/1151/))
- `resource/auth0_prompt_screen_partials`: Add support to set `form_content` in insertion_points ([#1151](https://github.com/auth0/terraform-provider-auth0/pull/1151/))
- `resource/auth0_client`: Add support to set options for `google` as part of `native_social_login` ([#1150](https://github.com/auth0/terraform-provider-auth0/pull/1150/))
- `resource/auth0_branding_theme`: Add support to set `captcha_widget_theme` property ([#1154](https://github.com/auth0/terraform-provider-auth0/pull/1154/))
- `resource/auth0_trigger_action`: Add `custom-token-exchange` and `custom-email-provider` to list of supported triggers ([#1155](https://github.com/auth0/terraform-provider-auth0/pull/1155/))
- `resource/auth0_trigger_actions`: Add `custom-token-exchange` and `custom-email-provider` to list of supported triggers ([#1155](https://github.com/auth0/terraform-provider-auth0/pull/1155/))
- `resource/auth0_log_stream`: Add support to set `is_priority` property ([#1102](https://github.com/auth0/terraform-provider-auth0/pull/1102/))

## v1.12.0

FEATURES:

- `resource/auth0_prompt_screen_renderer`: Add support for new screens (`EA` Release) ([#1144](https://github.com/auth0/terraform-provider-auth0/pull/1144/))

## v1.11.1

BUG FIXES:

- `resource/auth0_client`: Add missing expand/flatten rules for `token_exchange` param ([#1145](https://github.com/auth0/terraform-provider-auth0/pull/1145/))
- `resource/auth0_action`: Add clause to support node18 action for `custom-token-exchange` trigger ([#1145](https://github.com/auth0/terraform-provider-auth0/pull/1145/))

## v1.11.0

FEATURES:

- `resource/auth0_token_exchange_profile`: Add a resource for managing Token Exchange Profile ([#1119](https://github.com/auth0/terraform-provider-auth0/pull/1119))
- `data-source/auth0_token_exchange_profile`: Add a data-source for retrieving Token Exchange Profile ([#1119](https://github.com/auth0/terraform-provider-auth0/pull/1119))

ENHANCEMENTS:

- `resource/auth0_client`: Add support to set `token_exchange` property for a client ([#1119](https://github.com/auth0/terraform-provider-auth0/pull/1119))
- `resource/auth0_connection`: Add support to set `authentication_methods` and `passkey_options` property for a connection ([#1099](https://github.com/auth0/terraform-provider-auth0/pull/1099))

## v1.10.0

ENHANCEMENTS:

- `resource/auth0_connection` - Add a Support `password reset by otp code` email template and `verification_method` field in connection schema. ([#1113](https://github.com/auth0/terraform-provider-auth0/pull/1113/))
- `resource/auth0_connection` - Support never_on_login as an allowed value for set_user_root_attributes ([#1123](https://github.com/auth0/terraform-provider-auth0/pull/1123/))

BUG FIXES:

- `resource/auth0_action` - Fix: Dynamic block for action.Secrets and iterates via k/v ([#1115](https://github.com/auth0/terraform-provider-auth0/pull/1115/))
- `data-source/auth0_connection`- Fix: IdP-initiated SSO Behavior by adding the missing enabled field to options param connections ([#1105](https://github.com/auth0/terraform-provider-auth0/pull/1105/))
- `resource/auth0_flow` - Fix: Update example and docs for auth0_flow resource([#1129](https://github.com/auth0/terraform-provider-auth0/pull/1129/))
- `resource/auth0_prompt_screen_renderer` - Fix: Update example and docs for auth0_prompt_screen_renderer resource([#1127](https://github.com/auth0/terraform-provider-auth0/pull/1127/))

NOTES:

- Update workflow to install terraform manually since ubuntu image has removed it ([#1116](https://github.com/auth0/terraform-provider-auth0/pull/1116/))

## v1.9.1

ENHANCEMENTS:

- `resource/auth0_prompt_screen_renderer`: Update docs & unit tests related to auth0_prompt_screen_renderer (`EA` Release) ([#1101](https://github.com/auth0/terraform-provider-auth0/pull/1101/))
- `resource/auth0_flow_vault_connection`: Update `setup` & `ready` attributes schema for auth0_flow_vault_connection ([#1103](https://github.com/auth0/terraform-provider-auth0/pull/1103/))

## v1.9.0

FEATURES:

- `resource/auth0_prompt_screen_renderer`: Add a resource for configuring the settings of prompt-screen ([#1077](https://github.com/auth0/terraform-provider-auth0/pull/1077))
- `data-source/auth0_prompt_screen_renderer`: Add a data-source for retrieving prompt-screen settings ([#1077](https://github.com/auth0/terraform-provider-auth0/pull/1077))

## v1.8.0

FEATURES:

- `resource/auth0_self_service_profile_custom_text`: Add new resource which allow to set custom text for SSO Profile ([#1075](https://github.com/auth0/terraform-provider-auth0/pull/1075/))
- `data-source/auth0_clients`: Add data-source which allows retrieving a list of clients with filters ([#1080](https://github.com/auth0/terraform-provider-auth0/pull/1080/))

ENHANCEMENTS:

- `resource/auth0_client`: Add support for setting `oidc_logout`, which includes `backchannel_logout_urls` and `backchannel_logout_initiators`. The `backchannel_logout_initiators` property supports `mode` and `selected_initiators` for more granular control ([#1045](https://github.com/auth0/terraform-provider-auth0/pull/1045/))
- `resource/auth0_self_service_profile`: Add support for setting `name`, `description`, `allowed_strategies` ([#1075](https://github.com/auth0/terraform-provider-auth0/pull/1075/))

BUG FIXES:

- `resource/auth0_form`: Update messages property with expand rule ([#1088](https://github.com/auth0/terraform-provider-auth0/pull/1088/))

## v1.7.3

NOTES:
This is a placeholder change to bump the version, as we are trying to resolve issues publishing to the Terraform Registry.

## v1.7.2

BUG FIXES:

- `resource/auth0_flow`: Fixed an issue with updating flows ([#1058](https://github.com/auth0/terraform-provider-auth0/pull/1058/))
- `resource/auth0_form`: Fixed an issue with updating forms ([#1058](https://github.com/auth0/terraform-provider-auth0/pull/1058/))

ENHANCEMENTS:

- `provider`: Added explicit check for handling missing env variables ([#1065](https://github.com/auth0/terraform-provider-auth0/pull/1065/))
- `resource/auth0_email_provider`: Added support for Custom Email Provider ([#1064](https://github.com/auth0/terraform-provider-auth0/pull/1064/))

NOTES:

- `resource/auth0_trigger_action`: Remove IGA-\* triggers ([#1063](https://github.com/auth0/terraform-provider-auth0/pull/1063/))

## v1.7.1

BUG FIXES:

- `data-source/auth0_organization`: Implemented enhanced error handling to gracefully manage "Forbidden" errors when retrieving the list of client grants via the `auth0_organization` data source. This addresses cases where the feature is not enabled for the user, preventing the error from disrupting the process ([#1049](https://github.com/auth0/terraform-provider-auth0/pull/1049/))
- `resource/auth0_connection`: Updated documentation to clarify that `user_id_attribute` can be either `oid` or `sub` for Azure AD connections ([#1047](https://github.com/auth0/terraform-provider-auth0/pull/1047/))
- `resource/auth0_form`: Updated docs to use `auth0_form` in examples ([#1046](https://github.com/auth0/terraform-provider-auth0/pull/1046/))

ENHANCEMENTS:

- `data-source/auth0_roles`: Updated from `Offset Pagination` to `Checkpoint Pagination` to retrieve more than 1,000 role users ([#1048](https://github.com/auth0/terraform-provider-auth0/pull/1048/))

## v1.7.0

FEATURES:

- `resource/auth0_encryption_key_manager`: Add new resource for re-keying of tenant master key ([#1031](https://github.com/auth0/terraform-provider-auth0/pull/1031/))
- `resource/auth0_encryption_key_manager`: Add support for `customer_provided_root_key` for BYOK ([#1041](https://github.com/auth0/terraform-provider-auth0/pull/1041/))
- `resource/auth0_organization_client_grant`: Add new resource for managing association of client-grant and organization ([#1027](https://github.com/auth0/terraform-provider-auth0/pull/1027/))
- `resource/auth0_form`: Add new resource for managing Forms ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))
- `resource/auth0_flow`: Add new resource for managing Flows ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))
- `resource/auth0_flow_vault_connection`: Add new resource for managing Flow Vault Connection ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))
- `data-source/auth0_form`: Add a data-source for retrieving Form ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))
- `data-source/auth0_flow`: Add a data-source for retrieving Flow ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))
- `data-source/auth0_flow_vault_connection`: Add a data-source for retrieving Flow Vault Connection. ([#1039](https://github.com/auth0/terraform-provider-auth0/pull/1039/))

ENHANCEMENTS:

- `resource/auth0_connection`: Add support for `strategy_version` to be configurable ([#1024](https://github.com/auth0/terraform-provider-auth0/pull/1024/))
- `resource/auth0_connection`: Add support for `user_id_attribute` in options attribute for AzureAD connections ([#1028](https://github.com/auth0/terraform-provider-auth0/pull/1028/))
- `data-source/auth0_organization`: Add support to fetch list of associated client grants ([#1027](https://github.com/auth0/terraform-provider-auth0/pull/1027/))
- `resource/auth0_tenant`: Add support for `acr_values_supported`, `pushed_authorization_requests_supported` and `remove_alg_from_jwks` configuration ([#1015](https://github.com/auth0/terraform-provider-auth0/pull/1015/))
- `resource/auth0_client_credentials`: Add support for setting `signed_request_object`, `tls_client_auth` and `self_signed_tls_client_auth` ([#1015](https://github.com/auth0/terraform-provider-auth0/pull/1015/))
- `resource/auth0_client`: Add support for setting `compliance_level` and `require_proof_of_possession` ([#1015](https://github.com/auth0/terraform-provider-auth0/pull/1015/))
- `resource/auth0_resource_server`: Add support for setting `consent_policy`, `authorization_details`, `token_encryption` and `proof_of_possession` ([#1015](https://github.com/auth0/terraform-provider-auth0/pull/1015/))
- `data-source/auth0_client`: Add support to retrieve `signed_request_object`, `tls_client_auth`, `compliance_level` and `require_proof_of_possession` ([#1015](https://github.com/auth0/terraform-provider-auth0/pull/1015/))

BUG FIXES:

- `resource/auth0_prompt_screen_partial`: Ensure removal of insertion points ([#1043](https://github.com/auth0/terraform-provider-auth0/pull/1043/))

## v1.6.1

BUG FIXES:

- `resource/auth0_client`: Fixed an issue where the `default_organization` plan failed due to `ConflictsWith` and `RequiredWith` clauses in the schema ([#1021](https://github.com/auth0/terraform-provider-auth0/pull/1021))

## v1.6.0

FEATURES:

- `resource/auth0_prompt_screen_partial`: Add new resource to manage customized sign up and login experience. (1:1) ([#1013](https://github.com/auth0/terraform-provider-auth0/pull/1013))
- `resource/auth0_prompt_screen_partials`: Add new resource to manage customized sign up and login experience. (1:many) ([#1013](https://github.com/auth0/terraform-provider-auth0/pull/1013))
- `data_source/auth0_prompt_screen_partials`: Add new data source to retrieve prompt screen partials. ([#1013](https://github.com/auth0/terraform-provider-auth0/pull/1013))

ENHANCEMENTS:

- `resource/auth0_client`: Add Organizations for Client Credentials. ([#1009](https://github.com/auth0/terraform-provider-auth0/pull/1009))
- `resource/auth0_prompt_custom_text`: Add support for fetching the language list from a CDN for prompt custom text. ([#1006](https://github.com/auth0/terraform-provider-auth0/pull/1016))

BUG FIXES:

- `resource/auth0_connection`: Remove MinItems validation for precedence. ([#1017](https://github.com/auth0/terraform-provider-auth0/pull/1017))

NOTES:

- `resource/auth0_prompt_partials`: Deprecated in favor of `resource/auth0_prompt_screen_partial` and `resource/auth0_prompt_screen_partials`. ([#1013](https://github.com/auth0/terraform-provider-auth0/pull/1013))

## v1.5.0

FEATURES:

- `resource/auth0_connection`: Add new fields `attributes` and `precedence` to ConnectionOptions. ([#991](https://github.com/auth0/terraform-provider-auth0/pull/991))
- `resource/auth0_self_service_profile`: Add new resource for managing self-service profiles. ([#1008](https://github.com/auth0/terraform-provider-auth0/pull/1008))
- `data-source/auth0_self_service_profile`: Add a data source for retrieving self-service profiles. ([#1008](https://github.com/auth0/terraform-provider-auth0/pull/1008))

## v1.4.0

FEATURES:

- `resource/auth0_connection_scim_configuration`: Add a resource for managing SCIM(System for Cross-domain Identity Management) configuration. ([#980](https://github.com/auth0/terraform-provider-auth0/pull/980))
- `resource/auth0_prompt_custom_text`: Add new prompt values (`captcha`, `custom-form`, `customized-consent`, `passkeys`, `phone-identifier-challenge`, `phone-identifier-enrollment`) to the `auth0_prompt_custom_text` resource. ([#985](https://github.com/auth0/terraform-provider-auth0/pull/985))
- `data-source/auth0_connection_scim_configuration`: Add a data source for managing SCIM(System for Cross-domain Identity Management) configuration. ([#980](https://github.com/auth0/terraform-provider-auth0/pull/980))

ENHANCEMENTS:

- `resource/auth0_tenant`: Add support for `enable_sso` flag ([#972](https://github.com/auth0/terraform-provider-auth0/pull/972))

NOTES:

- `resource/auth0_tenant`: Deprecated the `require-pushed-authorization-requests` attribute. ([#986](https://github.com/auth0/terraform-provider-auth0/pull/986))

## v1.3.0

FEATURES:

- `resource/auth0_connection`: Add support for `is_signup_enabled` to support configuring sign-ups with Organization Membership ([#974](https://github.com/auth0/terraform-provider-auth0/pull/974))
- `resource/auth0_connection`: Add support for `show_as_button` to allow the button to be disabled in Organization Enterprise connections ([#974](https://github.com/auth0/terraform-provider-auth0/pull/974))
- `resource/auth0_resource_server`: Add Support for `rfc9068_profile` and `rfc9068_profile_authz` Token Dialects in Resource Server Configuration
- `data-source/auth0_organization`: Add `is_signup_enabled` to `connections` to indicate if sign-ups with Organization Membership are enabled ([#974](https://github.com/auth0/terraform-provider-auth0/pull/974))
- `data-source/auth0_organization`: Add `show_as_button` to `connections` to indicatate if button is disabled in Organization Enterprise connections ([#974](https://github.com/auth0/terraform-provider-auth0/pull/974))
  ([#973](https://github.com/auth0/terraform-provider-auth0/pull/973))

## v1.2.1

ENHANCEMENTS:

- Switched from `offset pagination` to `checkpoint pagination` when listing `organizations/members` to remove the 1000 result limit ([#965](https://github.com/auth0/terraform-provider-auth0/pull/965))

BUG FIXES:

- `resource/auth0_organization_member`: Resolve an issue where organization members were searched among a limited paginated result ([#964](https://github.com/auth0/terraform-provider-auth0/pull/964))

NOTES:

- `resource/auth0_role_permission`: Improved documentation by adding resource config and import examples ([#963](https://github.com/auth0/terraform-provider-auth0/pull/963))
- `resource/auth0_role_permissions`: Improved documentation by adding resource config and import examples ([#963](https://github.com/auth0/terraform-provider-auth0/pull/963))

## v1.2.0

FEATURES:

- `resource/auth0_prompt_partials`: Add new resource to manage prompt partials ([#918](https://github.com/auth0/terraform-provider-auth0/pull/918))

## v1.1.2

ENHANCEMENTS:

- `resource/auth0_action`: Prevent sending `secrets` and `dependencies` config if no changes triggered ([#903](https://github.com/auth0/terraform-provider-auth0/pull/903))

BUG FIXES:

- `resource/auth0_connection`: Fix PKCE values for OIDC connections ([#896](https://github.com/auth0/terraform-provider-auth0/pull/896))
- `resource/auth0_connection`: Allow `samlp` block to be defined as empty and inherit default values ([#905](https://github.com/auth0/terraform-provider-auth0/pull/905))

## v1.1.1

BUG FIXES:

- `resource/auth0_client_grant`: Allowing `scopes` to be set as empty ([#888](https://github.com/auth0/terraform-provider-auth0/pull/888))

## v1.1.0

FEATURES:

- `resource/auth0_tenant`: Add support for `customize_mfa_in_postlogin_action` setting ([#871](https://github.com/auth0/terraform-provider-auth0/pull/871))

ENHANCEMENTS:

- `resource/auth0_client`: Set default `token_endpoint_auth_method` based on `app_type` on creation ([#878](https://github.com/auth0/terraform-provider-auth0/pull/878))

BUG FIXES:

- `resource/auth0_tenant`: Set default `idle_session_lifetime` and `session_lifetime` on import ([#849](https://github.com/auth0/terraform-provider-auth0/pull/849))
- `resource/auth0_connection`: Prevent panic when checking for database config secrets ([#864](https://github.com/auth0/terraform-provider-auth0/pull/864))
- `resource/auth0_branding`: Allow deleting the resource even on free tenants ([#875](https://github.com/auth0/terraform-provider-auth0/pull/875))
- `data-source/auth0_organization`: Fix how we fetch organizations by name ([#877](https://github.com/auth0/terraform-provider-auth0/pull/877))
- `resource/auth0_connection`: Add support for `disable_self_service_change_password` on AD connection options ([#874](https://github.com/auth0/terraform-provider-auth0/pull/874))

## v1.0.0

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.
- This release supports auto generated terraform configuration. [Check our guide for more info](https://registry.terraform.io/providers/auth0/auth0/latest/docs/guides/generate_terraform_config).

FEATURES:

- `resource/auth0_connection`: Add support for Line strategy ([#818](https://github.com/auth0/terraform-provider-auth0/pull/818))
- `resource/auth0_connection`: Add `pkce` and `attribute_map` settings to OIDC and Okta Workforce connection options ([#815](https://github.com/auth0/terraform-provider-auth0/pull/815))
- `resource/auth0_client`: Add support for pushed authorization requests setting ([#756](https://github.com/auth0/terraform-provider-auth0/pull/756))
- `resource/auth0_tenant`: Add support for pushed authorization requests setting ([#756](https://github.com/auth0/terraform-provider-auth0/pull/756))
- `resource/auth0_tenant`: Add support for `allow_organization_name_in_authentication_api` toggle ([#832](https://github.com/auth0/terraform-provider-auth0/pull/832))
- `data-source/auth0_pages`: Add new data source to retrieve Auth0 pages ([#706](https://github.com/auth0/terraform-provider-auth0/pull/706))
- `data-source/auth0_signing_keys`: Add new data source to retrieve signing keys for applications ([#839](https://github.com/auth0/terraform-provider-auth0/pull/839))

ENHANCEMENTS:

- `resource/auth0_branding`: Improve validation for universal login template body ([#819](https://github.com/auth0/terraform-provider-auth0/pull/819))
- `resource/auth0_client`: Improve DX for managing `is_token_endpoint_ip_header_trusted` ([#796](https://github.com/auth0/terraform-provider-auth0/pull/796))
- `resource/auth0_log_stream`: Improve resource schema ([#798](https://github.com/auth0/terraform-provider-auth0/pull/798))
- `data-source/auth0_role`: Add ability to retrieve users assigned to a role ([#758](https://github.com/auth0/terraform-provider-auth0/pull/758))
- `resource/auth0_email_provider`: Add support for `azure_cs` and `ms365` email providers ([#752](https://github.com/auth0/terraform-provider-auth0/pull/752))
- `resource/auth0_connection`: Add support for `decryption_key` on SAML Connection Options ([#755](https://github.com/auth0/terraform-provider-auth0/pull/755))
- `resource/auth0_tenant`: Add support for `OIDCLogoutPrompt` toggle ([#754](https://github.com/auth0/terraform-provider-auth0/pull/754))
- `resource/auth0_action`: Add support for GA version of Node 18 within `runtime` field ([#709](https://github.com/auth0/terraform-provider-auth0/pull/709), [#722](https://github.com/auth0/terraform-provider-auth0/pull/722))
- `resource/auth0_trigger_actions`: Add `password-reset-post-challenge` to available trigger bindings ([#726](https://github.com/auth0/terraform-provider-auth0/pull/726))
- `resource/auth0_trigger_action`: Add `password-reset-post-challenge` to available trigger bindings ([#746](https://github.com/auth0/terraform-provider-auth0/pull/746))
- `resource/auth0_*`: Improve how we check for 404 errors ([#727](https://github.com/auth0/terraform-provider-auth0/pull/727))
- `resource/auth0_client`: Add validation to prevent empty `mobile` block ([#742](https://github.com/auth0/terraform-provider-auth0/pull/742))
- `resource/auth0_prompt_custom_text`: Add support for six new languages ([#732](https://github.com/auth0/terraform-provider-auth0/pull/732))
- `resource/auth0_connection`: Add support for `map_user_id_to_id` options field for Google Workspace connections ([#840](https://github.com/auth0/terraform-provider-auth0/pull/840))

BUG FIXES:

- `resource/auth0_prompt_custom_text`: Prevent `"null"` string literal when importing resource ([#821](https://github.com/auth0/terraform-provider-auth0/pull/821))
- `resource/auth0_guardian`: Remove minor `phone.message_types` validation ([#820](https://github.com/auth0/terraform-provider-auth0/pull/820))
- `resource/auth0_connection`: Allow sending `null` values for `from` and `messagingServiceSID` in SMS connection options ([#829](https://github.com/auth0/terraform-provider-auth0/pull/829))
- `resource/auth0_connection`: Passing-through Google Workspace admin tokens when managing the connection ([#830](https://github.com/auth0/terraform-provider-auth0/pull/830))
- `resource/auth0_tenant`: Allow creating native apps with device code grant ([#833](https://github.com/auth0/terraform-provider-auth0/pull/833))
- `resource/auth0_client_credentials`: Stop requiring `read:client_keys` permission when reading the resource ([#795](https://github.com/auth0/terraform-provider-auth0/pull/795))
- `resource/auth0_connection`: Passing-through critical connection options for following connection types: Ping Federate, AD, Azure AD, SAML ([#802](https://github.com/auth0/terraform-provider-auth0/pull/802))
- `resource/*`: Fix pagination issues when fetching resources ([#807](https://github.com/auth0/terraform-provider-auth0/pull/807))
- `data-source/*`: Fix pagination issues when fetching data sources ([#807](https://github.com/auth0/terraform-provider-auth0/pull/807))
- `resource/auth0_client_grant`: Add validation to prevent empty string scope values ([#793](https://github.com/auth0/terraform-provider-auth0/pull/793))
- `provider`: Fix issue with rate limit retry mechanism ([#788](https://github.com/auth0/terraform-provider-auth0/pull/788))
- `resource/auth0_client`: Prevent sending empty payloads for client addons ([#759](https://github.com/auth0/terraform-provider-auth0/pull/759))
- `resource/auth0_connection`: Correctly expand `shopify` connection strategy types ([#728](https://github.com/auth0/terraform-provider-auth0/pull/728))
- `data-source/auth0_*`: Raise 404 errors when retrieving data sources ([#698](https://github.com/auth0/terraform-provider-auth0/pull/698))

BREAKING CHANGES:

- `resource/auth0_client`: Formally type the `addons` sub-properties ([#655](https://github.com/auth0/terraform-provider-auth0/pull/655), [#656](https://github.com/auth0/terraform-provider-auth0/pull/656), [#657](https://github.com/auth0/terraform-provider-auth0/pull/657), [#658](https://github.com/auth0/terraform-provider-auth0/pull/658), [#661](https://github.com/auth0/terraform-provider-auth0/pull/661), [#662](https://github.com/auth0/terraform-provider-auth0/pull/662), [#663](https://github.com/auth0/terraform-provider-auth0/pull/663), [#664](https://github.com/auth0/terraform-provider-auth0/pull/664), [#665](https://github.com/auth0/terraform-provider-auth0/pull/665), [#666](https://github.com/auth0/terraform-provider-auth0/pull/666), [#667](https://github.com/auth0/terraform-provider-auth0/pull/667), [#668](https://github.com/auth0/terraform-provider-auth0/pull/668), [#669](https://github.com/auth0/terraform-provider-auth0/pull/669), [#670](https://github.com/auth0/terraform-provider-auth0/pull/670), [#671](https://github.com/auth0/terraform-provider-auth0/pull/671), [#672](https://github.com/auth0/terraform-provider-auth0/pull/672), [#673](https://github.com/auth0/terraform-provider-auth0/pull/673), [#674](https://github.com/auth0/terraform-provider-auth0/pull/674), [#675](https://github.com/auth0/terraform-provider-auth0/pull/675), [#676](https://github.com/auth0/terraform-provider-auth0/pull/676), [#677](https://github.com/auth0/terraform-provider-auth0/pull/677), [#678](https://github.com/auth0/terraform-provider-auth0/pull/678), [#681](https://github.com/auth0/terraform-provider-auth0/pull/681), [#682](https://github.com/auth0/terraform-provider-auth0/pull/682))
- `resource/auth0_user`: Remove `roles` and `permissions` fields ([#703](https://github.com/auth0/terraform-provider-auth0/pull/703))
- `resource/auth0_resource_server`: Remove `scopes` field ([#703](https://github.com/auth0/terraform-provider-auth0/pull/703))
- `resource/auth0_global_client`: Remove resource ([#704](https://github.com/auth0/terraform-provider-auth0/pull/704))
- `data-source/auth0_global_client`: Remove data source ([#704](https://github.com/auth0/terraform-provider-auth0/pull/704))
- `resource/auth0_tenant`: Remove `change_password`, `error_page` and `guardian_mfa_page` fields ([#711](https://github.com/auth0/terraform-provider-auth0/pull/711))
- `resource/auth0_tenant`: Remove `universal_login` block ([#712](https://github.com/auth0/terraform-provider-auth0/pull/712))
- `resource/auth0_client`: Remove `client_secret_rotation_trigger` field ([#711](https://github.com/auth0/terraform-provider-auth0/pull/711))
- `resource/auth0_role`: Remove `permissions` field ([#714](https://github.com/auth0/terraform-provider-auth0/pull/714))
- `resource/auth0_organization_member`: Remove `roles` field ([#715](https://github.com/auth0/terraform-provider-auth0/pull/715))
- `resource/auth0_client_grant`: Rename `scope` field to `scopes` ([#717](https://github.com/auth0/terraform-provider-auth0/pull/717))
- `resource/auth0_*`: Align resource import separators ([#718](https://github.com/auth0/terraform-provider-auth0/pull/718))
- `resource/auth0_client`: Remove `client_secret` and `token_endpoint_auth_method` fields ([#725](https://github.com/auth0/terraform-provider-auth0/pull/725))
- `resource/auth0_email`: Remove `api_user` field ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_connection`: Remove `enabled_clients` field ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_trigger_binding`: Remove resource ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_email`: Rename resource to `auth0_email_provider` ([#731](https://github.com/auth0/terraform-provider-auth0/pull/731))

## v1.0.0-beta.4

NOTES:

- This release supports auto generated terraform configuration. [Check our guide for more info](https://registry.terraform.io/providers/auth0/auth0/latest/docs/guides/generate_terraform_config).
- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.

FEATURES:

- `resource/auth0_connection`: Add support for Line strategy ([#818](https://github.com/auth0/terraform-provider-auth0/pull/818))
- `resource/auth0_connection`: Add `pkce` and `attribute_map` settings to OIDC and Okta Workforce connection options ([#815](https://github.com/auth0/terraform-provider-auth0/pull/815))
- `resource/auth0_client`: Add support for pushed authorization requests setting ([#756](https://github.com/auth0/terraform-provider-auth0/pull/756))
- `resource/auth0_tenant`: Add support for pushed authorization requests setting ([#756](https://github.com/auth0/terraform-provider-auth0/pull/756))
- `resource/auth0_tenant`: Add support for `allow_organization_name_in_authentication_api` toggle ([#832](https://github.com/auth0/terraform-provider-auth0/pull/832))

ENHANCEMENTS:

- `resource/auth0_branding`: Improve validation for universal login template body ([#819](https://github.com/auth0/terraform-provider-auth0/pull/819))

BUG FIXES:

- `resource/auth0_prompt_custom_text`: Prevent `"null"` string literal when importing resource ([#821](https://github.com/auth0/terraform-provider-auth0/pull/821))
- `resource/auth0_guardian`: Remove minor `phone.message_types` validation ([#820](https://github.com/auth0/terraform-provider-auth0/pull/820))
- `resource/auth0_connection`: Allow sending `null` values for `from` and `messagingServiceSID` in SMS connection options ([#829](https://github.com/auth0/terraform-provider-auth0/pull/829))
- `resource/auth0_connection`: Passing-through Google Workspace admin tokens when managing the connection ([#830](https://github.com/auth0/terraform-provider-auth0/pull/830))
- `resource/auth0_tenant`: Allow creating native apps with device code grant ([#833](https://github.com/auth0/terraform-provider-auth0/pull/833))

## v1.0.0-beta.3

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.

ENHANCEMENTS:

- `resource/auth0_client`: Improve DX for managing `is_token_endpoint_ip_header_trusted` ([#796](https://github.com/auth0/terraform-provider-auth0/pull/796))
- `resource/auth0_log_stream`: Improve resource schema ([#798](https://github.com/auth0/terraform-provider-auth0/pull/798))

BUG FIXES:

- `resource/auth0_client_credentials`: Stop requiring `read:client_keys` permission when reading the resource ([#795](https://github.com/auth0/terraform-provider-auth0/pull/795))
- `resource/auth0_connection`: Passing-through critical connection options for following connection types: Ping Federate, AD, Azure AD, SAML ([#802](https://github.com/auth0/terraform-provider-auth0/pull/802))
- `resource/*`: Fix pagination issues when fetching resources ([#807](https://github.com/auth0/terraform-provider-auth0/pull/807))
- `data-source/*`: Fix pagination issues when fetching data sources ([#807](https://github.com/auth0/terraform-provider-auth0/pull/807))

## v1.0.0-beta.2

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.

BUG FIXES:

- `resource/auth0_client_grant`: Add validation to prevent empty string scope values ([#793](https://github.com/auth0/terraform-provider-auth0/pull/793))
- `provider`: Fix issue with rate limit retry mechanism ([#788](https://github.com/auth0/terraform-provider-auth0/pull/788))

## v1.0.0-beta.1

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.

ENHANCEMENTS:

- `data-source/auth0_role`: Add ability to retrieve users assigned to a role ([#758](https://github.com/auth0/terraform-provider-auth0/pull/758))
- `resource/auth0_email_provider`: Add support for `azure_cs` and `ms365` email providers ([#752](https://github.com/auth0/terraform-provider-auth0/pull/752))
- `resource/auth0_connection`: Add support for `decryption_key` on SAML Connection Options ([#755](https://github.com/auth0/terraform-provider-auth0/pull/755))
- `resource/auth0_tenant`: Add support for `OIDCLogoutPrompt` toggle ([#754](https://github.com/auth0/terraform-provider-auth0/pull/754))

BUG FIXES:

- `resource/auth0_client`: Prevent sending empty payloads for client addons ([#759](https://github.com/auth0/terraform-provider-auth0/pull/759))

## v1.0.0-beta.0

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the breaking changes that were added in this release.

FEATURES:

- `data-source/auth0_pages`: Add new data source to retrieve Auth0 pages ([#706](https://github.com/auth0/terraform-provider-auth0/pull/706))

ENHANCEMENTS:

- `resource/auth0_action`: Add support for GA version of Node 18 within `runtime` field ([#709](https://github.com/auth0/terraform-provider-auth0/pull/709), [#722](https://github.com/auth0/terraform-provider-auth0/pull/722))
- `resource/auth0_trigger_actions`: Add `password-reset-post-challenge` to available trigger bindings ([#726](https://github.com/auth0/terraform-provider-auth0/pull/726))
- `resource/auth0_trigger_action`: Add `password-reset-post-challenge` to available trigger bindings ([#746](https://github.com/auth0/terraform-provider-auth0/pull/746))
- `resource/auth0_*`: Improve how we check for 404 errors ([#727](https://github.com/auth0/terraform-provider-auth0/pull/727))
- `resource/auth0_client`: Add validation to prevent empty `mobile` block ([#742](https://github.com/auth0/terraform-provider-auth0/pull/742))
- `resource/auth0_prompt_custom_text`: Add support for six new languages ([#732](https://github.com/auth0/terraform-provider-auth0/pull/732))

BUG FIXES:

- `resource/auth0_connection`: Correctly expand `shopify` connection strategy types ([#728](https://github.com/auth0/terraform-provider-auth0/pull/728))
- `data-source/auth0_*`: Raise 404 errors when retrieving data sources ([#698](https://github.com/auth0/terraform-provider-auth0/pull/698))

BREAKING CHANGES:

- `resource/auth0_client`: Formally type the `addons` sub-properties ([#655](https://github.com/auth0/terraform-provider-auth0/pull/655), [#656](https://github.com/auth0/terraform-provider-auth0/pull/656), [#657](https://github.com/auth0/terraform-provider-auth0/pull/657), [#658](https://github.com/auth0/terraform-provider-auth0/pull/658), [#661](https://github.com/auth0/terraform-provider-auth0/pull/661), [#662](https://github.com/auth0/terraform-provider-auth0/pull/662), [#663](https://github.com/auth0/terraform-provider-auth0/pull/663), [#664](https://github.com/auth0/terraform-provider-auth0/pull/664), [#665](https://github.com/auth0/terraform-provider-auth0/pull/665), [#666](https://github.com/auth0/terraform-provider-auth0/pull/666), [#667](https://github.com/auth0/terraform-provider-auth0/pull/667), [#668](https://github.com/auth0/terraform-provider-auth0/pull/668), [#669](https://github.com/auth0/terraform-provider-auth0/pull/669), [#670](https://github.com/auth0/terraform-provider-auth0/pull/670), [#671](https://github.com/auth0/terraform-provider-auth0/pull/671), [#672](https://github.com/auth0/terraform-provider-auth0/pull/672), [#673](https://github.com/auth0/terraform-provider-auth0/pull/673), [#674](https://github.com/auth0/terraform-provider-auth0/pull/674), [#675](https://github.com/auth0/terraform-provider-auth0/pull/675), [#676](https://github.com/auth0/terraform-provider-auth0/pull/676), [#677](https://github.com/auth0/terraform-provider-auth0/pull/677), [#678](https://github.com/auth0/terraform-provider-auth0/pull/678), [#681](https://github.com/auth0/terraform-provider-auth0/pull/681), [#682](https://github.com/auth0/terraform-provider-auth0/pull/682))
- `resource/auth0_user`: Remove `roles` and `permissions` fields ([#703](https://github.com/auth0/terraform-provider-auth0/pull/703))
- `resource/auth0_resource_server`: Remove `scopes` field ([#703](https://github.com/auth0/terraform-provider-auth0/pull/703))
- `resource/auth0_global_client`: Remove resource ([#704](https://github.com/auth0/terraform-provider-auth0/pull/704))
- `data-source/auth0_global_client`: Remove data source ([#704](https://github.com/auth0/terraform-provider-auth0/pull/704))
- `resource/auth0_tenant`: Remove `change_password`, `error_page` and `guardian_mfa_page` fields ([#711](https://github.com/auth0/terraform-provider-auth0/pull/711))
- `resource/auth0_tenant`: Remove `universal_login` block ([#712](https://github.com/auth0/terraform-provider-auth0/pull/712))
- `resource/auth0_client`: Remove `client_secret_rotation_trigger` field ([#711](https://github.com/auth0/terraform-provider-auth0/pull/711))
- `resource/auth0_role`: Remove `permissions` field ([#714](https://github.com/auth0/terraform-provider-auth0/pull/714))
- `resource/auth0_organization_member`: Remove `roles` field ([#715](https://github.com/auth0/terraform-provider-auth0/pull/715))
- `resource/auth0_client_grant`: Rename `scope` field to `scopes` ([#717](https://github.com/auth0/terraform-provider-auth0/pull/717))
- `resource/auth0_*`: Align resource import separators ([#718](https://github.com/auth0/terraform-provider-auth0/pull/718))
- `resource/auth0_client`: Remove `client_secret` and `token_endpoint_auth_method` fields ([#725](https://github.com/auth0/terraform-provider-auth0/pull/725))
- `resource/auth0_email`: Remove `api_user` field ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_connection`: Remove `enabled_clients` field ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_trigger_binding`: Remove resource ([#730](https://github.com/auth0/terraform-provider-auth0/pull/730))
- `resource/auth0_email`: Rename resource to `auth0_email_provider` ([#731](https://github.com/auth0/terraform-provider-auth0/pull/731))

## 0.50.2

ENHANCEMENTS:

- `resource/auth0_action`: Add node18 GA (`node18-actions`) option to `runtime`([#803](https://github.com/auth0/terraform-provider-auth0/pull/803))

## 0.50.1

BUG FIXES:

- `resource/auth0_connection`: Passing-through critical connection options for following connection types: Ping Federate, AD, Azure AD, SAML([#786](https://github.com/auth0/terraform-provider-auth0/pull/786))

## 0.50.0

FEATURES:

- `resource/auth0_pages`: Add new resource to manage Auth0 pages (`change_password`, `error`, `guardian_mfa`, `login`) ([#691](https://github.com/auth0/terraform-provider-auth0/pull/691))

ENHANCEMENTS:

- `resource/auth0_client`: Add `post_login_prompt` to available options for the `organization_require_behavior` attribute ([#680](https://github.com/auth0/terraform-provider-auth0/pull/680))
- `resource/auth0_connection`: Relax `metadata` validation by not requiring key length to be between 0 and 10 characters ([#685](https://github.com/auth0/terraform-provider-auth0/pull/685))

BUG FIXES:

- `resource/auth0_organization_connections`, `resource/auth0_organization_members`: Address a bug causing inconsistencies in the safeguarding process, ensuring reliable protection against erasing unintended modifications ([#645](https://github.com/auth0/terraform-provider-auth0/pull/645))
- `resource/auth0_organization_members`: Address a bug that prevented the creation of organization members when the member list was empty ([#646](https://github.com/auth0/terraform-provider-auth0/pull/646))
- `resource/auth0_connection`, `resource/auth0_organization_member`,`resource/auth0_user`: Update diffing algorithm to address a bug where the order of additions and removals was causing incorrect results ([#650](https://github.com/auth0/terraform-provider-auth0/pull/650))
- `resource/auth0_connection`: Remove invalid connection strategies ([#694](https://github.com/auth0/terraform-provider-auth0/pull/694))
- `resource/auth0_client`: Modify the behavior to only allow the update of the `is_token_endpoint_ip_header_trusted` setting after the client has been created successfully ([#696](https://github.com/auth0/terraform-provider-auth0/pull/696))
- `resource/auth0_branding`: Addressed a bug that prevented the deletion of the template when the universal login block was removed ([#695](https://github.com/auth0/terraform-provider-auth0/pull/695))

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md) to navigate the deprecations that were added in this release.

## 0.49.0

FEATURES:

- `data-source/auth0_organization`: Add members ([#615](https://github.com/auth0/terraform-provider-auth0/pull/615))
- `resource/auth0_organization_connections`: Add new resource to manage a 1:many relationship between an organization and its enabled connections ([#610](https://github.com/auth0/terraform-provider-auth0/pull/610))
- `resource/auth0_organization_members`: Add new resource to manage a 1:many relationship between an organization and its members ([#614](https://github.com/auth0/terraform-provider-auth0/pull/614))
- `resource/auth0_organization_member_role`: Add new resource to manage a 1:1 relationship between an organization member and its roles ([#622](https://github.com/auth0/terraform-provider-auth0/pull/622))
- `resource/auth0_organization_member_roles`: Add new resource to manage a 1:many relationship between an organization member and its roles ([#617](https://github.com/auth0/terraform-provider-auth0/pull/617))
- `resource/auth0_trigger_action`: Add new resource to manage a 1:1 relationship between a trigger binding and an action ([#612](https://github.com/auth0/terraform-provider-auth0/pull/612), [#621](https://github.com/auth0/terraform-provider-auth0/pull/621))
- `resource/auth0_trigger_actions`: Add new resource to manage a 1:many relationship between a trigger binding and actions ([#613](https://github.com/auth0/terraform-provider-auth0/pull/613))

BUG FIXES:

- `resource/auth0_client_credentials`: Correctly set ID when importing ([#608](https://github.com/auth0/terraform-provider-auth0/pull/608))
- `resource/auth0_connection`: More consistent `set_user_root_attributes` behavior for enterprise connections ([#619](https://github.com/auth0/terraform-provider-auth0/pull/619))
- `resource/auth0_user_role`: Enable importing of resource ([#629](https://github.com/auth0/terraform-provider-auth0/pull/629))
- `resource/auth0_user_permissions`: Update diffing algorithm to address a bug where the order of additions and removals was causing incorrect results ([#630](https://github.com/auth0/terraform-provider-auth0/pull/630))
- `resource/auth0_role_permissions`: Update diffing algorithm to address a bug where the order of additions and removals was causing incorrect results ([#632](https://github.com/auth0/terraform-provider-auth0/pull/632))
- `resource/auth0_trigger_action`: Fix delete logic ([#639](https://github.com/auth0/terraform-provider-auth0/pull/639))

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md)
  to navigate the deprecations that were added in this release.

## 0.48.0

FEATURES:

- `resource/auth0_client_credentials`: Add new resource to manage client credentials (`client_secret`, `private_key_jwt`, `authentication_methods`) ([#588](https://github.com/auth0/terraform-provider-auth0/pull/588))
- `resource/auth0_resource_server_scopes`: Add new resource to manage a 1:many relationship between the resource server (API) and its scopes (permissions) ([#600](https://github.com/auth0/terraform-provider-auth0/pull/600))
- `resource/auth0_resource_server_scope`: Add new resource to manage a 1:1 relationship between the resource server (API) and its scopes (permissions) ([#589](https://github.com/auth0/terraform-provider-auth0/pull/589))

BUG FIXES:

- `resource/auth0_connection`: Fix json tag for `forward_request_info` attribute ([#591](https://github.com/auth0/terraform-provider-auth0/pull/591))
- Fix import issue on several resources (`auth0_connection_clients`, `auth0_user_permissions`, `auth0_user_roles`, `auth0_role_permissions`) ([#594](https://github.com/auth0/terraform-provider-auth0/pull/594), [#595](https://github.com/auth0/terraform-provider-auth0/pull/595), [#596](https://github.com/auth0/terraform-provider-auth0/pull/596), [#597](https://github.com/auth0/terraform-provider-auth0/pull/597))
- `resource/auth0_connection`: Fix issue with setting `set_user_root_attributes` to `on_each_login` for Microsoft Azure AD Connections ([#602](https://github.com/auth0/terraform-provider-auth0/pull/602))

NOTES:

- New guides on how to achieve 0 downtime client credentials were added in this release ([#592](https://github.com/auth0/terraform-provider-auth0/pull/592))
- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md)
  to navigate the deprecations that were added in this release.

## 0.47.0

FEATURES:

- `resource/auth0_connection_clients`: Add new resource to manage a 1:many relationship between the connection and its enabled clients ([#568](https://github.com/auth0/terraform-provider-auth0/pull/568))
- `resource/auth0_user_permission`: Add new resource to manage a 1:1 relationship between the user and its permissions ([#574](https://github.com/auth0/terraform-provider-auth0/pull/574))
- `resource/auth0_user_permissions`: Add new resource to manage a 1:many relationship between the user and its permissions ([#578](https://github.com/auth0/terraform-provider-auth0/pull/578))
- `resource/auth0_user_role`: Add new resource to manage a 1:1 relationship between the user and its roles ([#580](https://github.com/auth0/terraform-provider-auth0/pull/580))
- `resource/auth0_user_roles`: Add new resource to manage a 1:many relationship between the user and its roles ([#579](https://github.com/auth0/terraform-provider-auth0/pull/579))
- `resource/auth0_role_permission`: Add new resource to manage a 1:1 relationship between the role and its permissions ([#582](https://github.com/auth0/terraform-provider-auth0/pull/582))
- `resource/auth0_role_permissions`: Add new resource to manage a 1:many relationship between the role and its permissions ([#583](https://github.com/auth0/terraform-provider-auth0/pull/583))
- `resource/auth0_user`: Add new readonly `permissions` attribute ([#572](https://github.com/auth0/terraform-provider-auth0/pull/572))
- `resource/auth0_client`: Add OIDC Back-Channel Logout support ([#581](https://github.com/auth0/terraform-provider-auth0/pull/581))
- `resource/auth0_role`: Add `description` and `resource_server_name` read-only fields to `permissions` ([#581](https://github.com/auth0/terraform-provider-auth0/pull/581))

BUG FIXES:

- Fix created import ID on association resource ([#569](https://github.com/auth0/terraform-provider-auth0/pull/569))

NOTES:

- :warning: Check our [migration guide](https://github.com/auth0/terraform-provider-auth0/blob/main/MIGRATION_GUIDE.md)
  to navigate the deprecations that were added in this release.

## 0.46.0

BUG FIXES:

- `resource/auth0_resource_server`: Remove invalid `options` attribute from schema ([#551](https://github.com/auth0/terraform-provider-auth0/pull/551))
- `resource/auth0_trigger_binding`: Fix `trigger` import issue ([#554](https://github.com/auth0/terraform-provider-auth0/pull/554))
- `data-source/auth0_resource_server`: Fix auth0 management api data source not reading `scopes` ([#555](https://github.com/auth0/terraform-provider-auth0/pull/555))
- `resource/auth0_connection`: Fix faulty diffs when setting the `metadata_xml` on a SAML connection ([#559](https://github.com/auth0/terraform-provider-auth0/pull/559))
- `resource/auth0_connection_client`: Stop overriding internally the imported ID for this resource ([#562](https://github.com/auth0/terraform-provider-auth0/pull/562))
- `resource/auth0_organization_connection`: Stop overriding internally the imported ID for this resource ([#562](https://github.com/auth0/terraform-provider-auth0/pull/562))
- `resource/auth0_organization_member`: Stop overriding internally the imported ID for this resource ([#562](https://github.com/auth0/terraform-provider-auth0/pull/562))

FEATURES:

- `resource/auth0_guardian`: Add support for `direct` provider within `push` MFA ([#535](https://github.com/auth0/terraform-provider-auth0/pull/535))

ENHANCEMENTS:

- `resource/auth0_tenant`: Add support for `mfa_show_factor_list_on_enrollment` flag ([#561](https://github.com/auth0/terraform-provider-auth0/pull/561))

NOTES:

- :warning: The removal of the `options` attribute from the `auth0_resource_server` resource, while technically a breaking change,
  should not cause any issues as the API wasn't accepting this parameter.

## 0.45.0

BUG FIXES:

- `resource/auth0_branding_theme`: Fixed typo in `fonts.links_style` validation ([#523](https://github.com/auth0/terraform-provider-auth0/pull/523))
- `data-source/auth0_resource_server`: Fixed data source to always return the id instead of the identifier ([#532](https://github.com/auth0/terraform-provider-auth0/pull/532))

FEATURES:

- `data-source/auth0_custom_domain`: Added data source to fetch custom domain ([#526](https://github.com/auth0/terraform-provider-auth0/pull/526))
- `resource/auth0_connection`: Added support for ping federate connections ([#527](https://github.com/auth0/terraform-provider-auth0/pull/527))

ENHANCEMENTS:

- `resource/auth0_client_grant`: Check if client grant already exists before creating ([#529](https://github.com/auth0/terraform-provider-auth0/pull/529))
- `resource/auth0_connection`: Added `disable_self_service_change_password` flag to database connection ([#525](https://github.com/auth0/terraform-provider-auth0/pull/525))

NOTES:

- Updated docs for `auth0_role` resource ([#524](https://github.com/auth0/terraform-provider-auth0/pull/524))

## 0.44.1

BUG FIXES:

- `resource/auth0_prompt_custom_text`: Added missing status prompt type ([#513](https://github.com/auth0/terraform-provider-auth0/pull/513))
- `data-source/auth0_connection`: Moved check for config secrets from the read to the update func ([#517](https://github.com/auth0/terraform-provider-auth0/pull/517))

ENHANCEMENTS:

- `resource/auth0_branding_theme`: Made fields optional ([#499](https://github.com/auth0/terraform-provider-auth0/pull/499))

NOTES:

- Added docs on available log stream types ([#462](https://github.com/auth0/terraform-provider-auth0/pull/462))
- Added docs on how to obtain the custom domain id for importing `auth0_custom_domain` resources ([#463](https://github.com/auth0/terraform-provider-auth0/pull/463))

## 0.44.0

BUG FIXES:

- `resource/auth0_prompt_custom_text`: Added missing prompt types ([#506](https://github.com/auth0/terraform-provider-auth0/pull/506))
- `resource/auth0_branding`: Fixed resource to allow managing only the universal login ([#506](https://github.com/auth0/terraform-provider-auth0/pull/506))

FEATURES:

- `data-source/auth0_connection`: Added data source to fetch connection information ([#470](https://github.com/auth0/terraform-provider-auth0/pull/470))
- `data-source/auth0_resource_server`: Added data source to fetch resource server information ([#477](https://github.com/auth0/terraform-provider-auth0/pull/477))
- `data-source/auth0_organization`: Added data source to fetch organization information ([#475](https://github.com/auth0/terraform-provider-auth0/pull/475))
- `data-source/auth0_tenant`: Expanded data source to fetch all the tenant information ([#479](https://github.com/auth0/terraform-provider-auth0/pull/479))
- `data-source/auth0_user`: Added data source to fetch user information ([#481](https://github.com/auth0/terraform-provider-auth0/pull/481))
- `data-source/auth0_role`: Added data source to fetch role information ([#483](https://github.com/auth0/terraform-provider-auth0/pull/483))
- `data-source/auth0_attack_protection`: Added data source to fetch attack protection information ([#485](https://github.com/auth0/terraform-provider-auth0/pull/485))
- `data-source/auth0_branding`: Added data source to fetch branding information ([#500](https://github.com/auth0/terraform-provider-auth0/pull/500))
- `data-source/auth0_branding_theme`: Added data source to fetch branding theme information ([#500](https://github.com/auth0/terraform-provider-auth0/pull/500))
- `resource/auth0_branding_theme`: Simplified management of this resource to no longer force a user to import the resource if already existing ([#504](https://github.com/auth0/terraform-provider-auth0/pull/504))

NOTES:

- `resource/auth0_connection`: Updated connection docs ([#471](https://github.com/auth0/terraform-provider-auth0/pull/471))
- `resource/auth0_tenant`: Added deprecation notice to `flags.universal_login` ([#503](https://github.com/auth0/terraform-provider-auth0/pull/503))

## 0.43.0

BUG FIXES:

- `resource/auth0_guardian`: Allow updating message templates for `phone-message-hook` sms provider ([#444](https://github.com/auth0/terraform-provider-auth0/pull/444))
- `resource/auth0_branding`: Manage universal-login body only if custom domains are set ([#446](https://github.com/auth0/terraform-provider-auth0/pull/446))
- `resource/auth0_connection`: Set `authorization_endpoint`, `issuer`, `jws_uri`, `token_endpoint`, `user_info_endpoint` as `Computed` to prevent diff issues ([#443](https://github.com/auth0/terraform-provider-auth0/pull/443))
- `resource/auth0_user`: Only send changed fields when updating a user ([#453](https://github.com/auth0/terraform-provider-auth0/pull/453))
- `resource/auth0_*`: Relax url schema validation for `initiate_login_uri`, `apple_app_link`, `google_app_link`, `default_redirection_uri` to allow to be set to empty ([#453](https://github.com/auth0/terraform-provider-auth0/pull/453))

FEATURES:

- `resource/auth0_log_stream`: Added support for segment log stream type ([#437](https://github.com/auth0/terraform-provider-auth0/pull/437))
- `resource/auth0_action`: Added `node18` to runtime options ([#442](https://github.com/auth0/terraform-provider-auth0/pull/442))
- `resource/auth0_attack_protection`: Added support for `breached_password_detection.stage` ([#445](https://github.com/auth0/terraform-provider-auth0/pull/445))
- `resource/auth0_connection`: Added support for `enable_script_context` to db connections ([#452](https://github.com/auth0/terraform-provider-auth0/pull/452))
- `resource/auth0_connection`: Added support for `fed_metadata_xml` to adfs connections ([#458](https://github.com/auth0/terraform-provider-auth0/pull/458))
- `resource/auth0_connection`: Added support for `icon_url` to okta connections ([#459](https://github.com/auth0/terraform-provider-auth0/pull/459))

NOTES:

- `resource/auth0_client`: Updated `client_secret_rotation_trigger` docs ([#439](https://github.com/auth0/terraform-provider-auth0/pull/439))
- `resource/auth0_client`: Updated `cross_origin_auth` docs ([#456](https://github.com/auth0/terraform-provider-auth0/pull/456))

## 0.42.0

BUG FIXES:

- `resource/auth0_connection_client`, `resource/auth0_organization_connection`, `resource/auth0_organization_member`:
  Fixed concurrency issue ([#425](https://github.com/auth0/terraform-provider-auth0/pull/425))

BREAKING CHANGES:

- `resource/auth0_guardian`: Redesigned how mfa types get enabled ([#423](https://github.com/auth0/terraform-provider-auth0/pull/423))
  - It is now necessary to explicitly set the enabled attribute on all mfa types. Please check the [auth0_guardian](https://registry.terraform.io/providers/auth0/auth0/latest/docs/resources/guardian) docs for more info.

## 0.41.0

BREAKING CHANGES:

- `resource/auth0_connection`: Removed `enabled_clients` field ([#421](https://github.com/auth0/terraform-provider-auth0/pull/421))
  - It is necessary to migrate all `enabled_clients` on the `auth0_connection` resource to the [auth0_connection_client](https://registry.terraform.io/providers/auth0/auth0/latest/docs/resources/connection_client) resource.

## 0.40.1

FEATURES:

- `resource/auth0_log_stream`: Added support for Mixpanel log streams ([#408](https://github.com/auth0/terraform-provider-auth0/pull/408))

BUG FIXES:

- `resource/auth0_guardian`: Added `provider` to `push` mfa to fix `sns` settings not getting propagated ([#415](https://github.com/auth0/terraform-provider-auth0/pull/415))
- Prevent panic on null values when iterating over map elements ([#413](https://github.com/auth0/terraform-provider-auth0/pull/413))

## 0.40.0

FEATURES:

- `resource/auth0_connection_client`: Added new resource to manage enabled clients on a connection ([#379](https://github.com/auth0/terraform-provider-auth0/pull/379))
- `resource/auth0_connection`: Added support for `okta` connection type ([#395](https://github.com/auth0/terraform-provider-auth0/pull/395))
- `resource/auth0_email`: Added `settings` field ([#394](https://github.com/auth0/terraform-provider-auth0/pull/394))

ENHANCEMENTS:

- `resource/auth0_connection`: Added documentation for connection options for all strategy types ([#383](https://github.com/auth0/terraform-provider-auth0/pull/383))
- `resource/auth0_client`: Relaxed validation rules on initiate_login_uri to match API ([#389](https://github.com/auth0/terraform-provider-auth0/pull/389))
- `resource/auth0_email`: Update email provider if already existing when creating it ([#377](https://github.com/auth0/terraform-provider-auth0/pull/377))
- `resource/auth0_email`: Added validation to all attributes ([#391](https://github.com/auth0/terraform-provider-auth0/pull/391))

NOTES:

- `resource/auth0_email`: Deprecated `api_user` field ([#392](https://github.com/auth0/terraform-provider-auth0/pull/392))

## 0.39.0

FEATURES:

- `resource/auth0_client`: Added `addons.samlp.issuer` ([#334](https://github.com/auth0/terraform-provider-auth0/pull/334))
- `resource/auth0_client`: Added `client_aliases` ([#367](https://github.com/auth0/terraform-provider-auth0/pull/367))
- `resource/auth0_custom_domain`: Added `custom_client_ip_header` and `tls_policy` ([#335](https://github.com/auth0/terraform-provider-auth0/pull/335))

BUG FIXES:

- `resource/auth0_branding`: Ignored 404 error when fetching universal login content ([#359](https://github.com/auth0/terraform-provider-auth0/pull/359))
- `resource/auth0_branding_theme`: Improved precision of fields with `float64` instead of `int` ([#369](https://github.com/auth0/terraform-provider-auth0/pull/369))
- `resource/auth0_resource_server`: Fixed managing auth0 management api ([#374](https://github.com/auth0/terraform-provider-auth0/pull/374))
- `resource/auth0_client`: Fixed update behavior of `client_metadata` ([#362](https://github.com/auth0/terraform-provider-auth0/pull/362))
- `resource/auth0_connection`: Added validation on `identity_api` for `waad` connections ([#361](https://github.com/auth0/terraform-provider-auth0/pull/361))

NOTES:

- `resource/auth0_resource_server`: Improved RBAC docs ([#371](https://github.com/auth0/terraform-provider-auth0/pull/371))
- `resource/auth0_action`: Added guide on how to retrieve available action triggers ([#370](https://github.com/auth0/terraform-provider-auth0/pull/370))
- `resource/auth0_prompt_custom_text`: Escaped dollar sign references in docs ([#366](https://github.com/auth0/terraform-provider-auth0/pull/366))

## 0.38.0

This release focuses primarily on setting fields to empty values consistently across all resources.
For an in depth explanation please check: [#14](https://github.com/auth0/terraform-provider-auth0/issues/14#issuecomment-1271345897)

BUG FIXES:

- Allowed setting fields to empty consistently across all resources ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
- Correctly destroy resources by setting the ID to blank ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
- Stop ignoring non 404 errors when deleting resources ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
- `resource/auth0_prompt`: Set `universal_login_experience` and `webauthn_platform_first_factor` to `Computed` ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
- `resource/auth0_resource_server`: Set `skip_consent_for_verifiable_first_party_clients` and `enforce_policies` to `Computed` ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
- `resource/auth0_rule`: Set `enabled` to `Computed` ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))

BREAKING CHANGES:

- `resource/auth0_organization`: Removed deprecated `connections` field ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))
  - Please migrate all managed `connections` through the `auth0_organization` resource to the `auth0_organization_connection` resource.

NOTES:

- `resource/auth0_resource_server`: Changed `identifier` from `Optional` to `Required` ([#354](https://github.com/auth0/terraform-provider-auth0/pull/354))

## 0.37.1

BUG FIXES:

- `resource/auth0_client`: Fix how we expand `addons.samlp` ([#322](https://github.com/auth0/terraform-provider-auth0/pull/322))

NOTES:

- `resource/auth0_client`: Improve description of `app_type` attribute ([#325](https://github.com/auth0/terraform-provider-auth0/pull/325))

## 0.37.0

FEATURES:

- `resource/auth0_connection`: Prevented erasing `options.configuration` by mistake ([#307](https://github.com/auth0/terraform-provider-auth0/pull/307))

BUG FIXES:

- `resource/auth0_organization_connection`: Fixed issue with importing ([#301](https://github.com/auth0/terraform-provider-auth0/pull/301))
- `resource/auth0_organization_member`: Fixed issue with importing ([#302](https://github.com/auth0/terraform-provider-auth0/pull/302))
- `resource/auth0_connection`: Added missing field `set_user_root_attributes` to the auth0 connection ([#303](https://github.com/auth0/terraform-provider-auth0/pull/303))
- `data-source/auth0_client`: Fixed search by name through all available clients ([#306](https://github.com/auth0/terraform-provider-auth0/pull/306))
- `resource/auth0_email`: Refactored and removed `ForceNew` on secret fields ([#304](https://github.com/auth0/terraform-provider-auth0/pull/304))

NOTES:

- `resource/auth0_prompt`: Refactored and added additional test cases ([#305](https://github.com/auth0/terraform-provider-auth0/pull/305))
- Upgraded test recordings to go-vcr v3 ([#309](https://github.com/auth0/terraform-provider-auth0/pull/309))
- Removed unnecessary `MapData` struct from resource data helpers ([#310](https://github.com/auth0/terraform-provider-auth0/pull/310))

## 0.36.0

FEATURES:

- `resource/auth0_branding_theme`: Add new resource to manage branding themes ([#292](https://github.com/auth0/terraform-provider-auth0/pull/292))
- `provider`: Add ability to pass a custom audience when using client credentials flow ([#295](https://github.com/auth0/terraform-provider-auth0/pull/295))

NOTES:

- `auth0_action`: Improve `supported_triggers.version` description ([#287](https://github.com/auth0/terraform-provider-auth0/pull/287))
- `auth0_connection`: Improve `options.scopes` description ([#297](https://github.com/auth0/terraform-provider-auth0/pull/297))

## 0.35.0

FEATURES:

- `resource/auth0_action`: Throw error when encountering untracked action secrets ([#248](https://github.com/auth0/terraform-provider-auth0/pull/248))

NOTES:

- Reorganized project layout ([#262](https://github.com/auth0/terraform-provider-auth0/pull/262))
- Updated documentation and examples

## 0.34.0

FEATURES:

- `resource/auth0_prompt`: Added `webauthn_platform_first_factor` field ([#237](https://github.com/auth0/terraform-provider-auth0/pull/237))
- `resource/auth0_connection`: Added `auth_params` for passwordless email connections ([#235](https://github.com/auth0/terraform-provider-auth0/pull/235), [#240](https://github.com/auth0/terraform-provider-auth0/pull/240), [#241](https://github.com/auth0/terraform-provider-auth0/pull/241))
- `resource/auth0_connection`: Added support for multiple OAuth2 compatible strategies ([#239](https://github.com/auth0/terraform-provider-auth0/pull/235))
- `resource/auth0_organization_member`: Added new resource to manage organization members and their roles ([#256](https://github.com/auth0/terraform-provider-auth0/pull/256))
- `resource/auth0_organization_connection`: Added new resource to manage organization connections ([#253](https://github.com/auth0/terraform-provider-auth0/pull/253))

BUG FIXES:

- `resource/auth0_organization`: Fixed issue with not being able to update `connections` ([#244](https://github.com/auth0/terraform-provider-auth0/pull/244))
- `resource/auth0_organization`: Fixed issue with `metadata` field not getting set to empty ([#245](https://github.com/auth0/terraform-provider-auth0/pull/245), [#254](https://github.com/auth0/terraform-provider-auth0/pull/254))
- `resource/auth0_action`: Fix issue with not being able to update `dependencies` ([#247](https://github.com/auth0/terraform-provider-auth0/pull/247))
- `resource/auth0_user`: Fix infinite plan on `user_metadata` ([#249](https://github.com/auth0/terraform-provider-auth0/pull/249), [#250](https://github.com/auth0/terraform-provider-auth0/pull/250))

## 0.33.0

FEATURES:

- `resource/auth0_guardian`: Added webauthn MFA ([#213](https://github.com/auth0/terraform-provider-auth0/pull/213))
- `resource/auth0_guardian`: Added duo MFA ([#214](https://github.com/auth0/terraform-provider-auth0/pull/214))
- `resource/auth0_guardian`: Added push (Amazon SNS, custom app) MFA ([#215](https://github.com/auth0/terraform-provider-auth0/pull/215))
- `resource/auth0_guardian`: Added recovery code ([#216](https://github.com/auth0/terraform-provider-auth0/pull/216))
- `resource/auth0_tenant`: Added `session_cookie` field ([#220](https://github.com/auth0/terraform-provider-auth0/pull/220))
- `resource/auth0_client`: Added `sso_integration` as valid app type ([#221](https://github.com/auth0/terraform-provider-auth0/pull/221))
- `resource/auth0_email_template`: Added `include_email_in_redirect` field ([#229](https://github.com/auth0/terraform-provider-auth0/pull/229))
- `resource/auth0_connection`: Added `upstream_params` field ([#223](https://github.com/auth0/terraform-provider-auth0/pull/223))

## 0.32.0

FEATURES:

- `resource/auth0_connection`: Added `disable_sign_out` field to samlp connections ([#204](https://github.com/auth0/terraform-provider-auth0/pull/204))
- `resource/auth0_connection`: Added `metadata_xml` and `metadata_url` to connection schema ([#204](https://github.com/auth0/terraform-provider-auth0/pull/204))
- `resource/auth0_connection`: Added `signing_key` to samlp connections ([#210](https://github.com/auth0/terraform-provider-auth0/pull/210))
- `resource/auth0_connection`: Adding `pkce_enabled` field to Oauth2 connection options ([#212](https://github.com/auth0/terraform-provider-auth0/pull/212))
- `resource/auth0_tenant`: Added several missing tenant flags ([#208](https://github.com/auth0/terraform-provider-auth0/pull/208))

BREAKING CHANGES:

- `resource/auth0_connection`: Removed deprecated `options.app_domain` in connection resource ([#202](https://github.com/auth0/terraform-provider-auth0/pull/202))
- `resource/auth0_connection`: Changed `options.fields_map` from Map to String ([#207](https://github.com/auth0/terraform-provider-auth0/pull/207))
  - Please make sure to do a `terraform state rm auth0_connection.<resource name> && terraform import auth0_connection.<resource name> <connID>` in order to prevent issues due to the breaking change after upgrading to this version.

## 0.31.0

FEATURES:

- `resource/auth0_hook`: Add warnings for untracked hook secrets ([#189](https://github.com/auth0/terraform-provider-auth0/pull/189))
- `resource/auth0_log_stream`: Add datadog_region validation ([#192](https://github.com/auth0/terraform-provider-auth0/pull/192))
- `resource/auth0_connection`: Add computed to password\* fields in connection resource ([#191](https://github.com/auth0/terraform-provider-auth0/pull/191))
- `resource/auth0_connection`: Adding icon_url to OAuth2 connection types ([#196](https://github.com/auth0/terraform-provider-auth0/pull/196))

BUG FIXES:

- `resource/auth0_connection`: Fix crash with domain_aliases for ADFS ([#172](https://github.com/auth0/terraform-provider-auth0/pull/172))
- `resource/auth0_connection`: Fix subsequent updates to partial refresh_token object ([#187](https://github.com/auth0/terraform-provider-auth0/pull/187))
- `resource/auth0_tenant`: Setting session lifetime values as non-computed ([#193](https://github.com/auth0/terraform-provider-auth0/pull/193))
- `resource/auth0_user`: Preserve user ID casing in state ([#197](https://github.com/auth0/terraform-provider-auth0/pull/197))
- `resource/auth0_guardian`: Fix phone options issue#159 and refactor guardian resource implementation ([#195](https://github.com/auth0/terraform-provider-auth0/pull/195))

NOTES:

- Correct docs example typo binding_method to protocol_binding ([#179](https://github.com/auth0/terraform-provider-auth0/pull/179))
- Enabled http recordings with go-vcr to be used within tests for more reliable testing
- Adding documentation for passwordless email connection ([#179](https://github.com/auth0/terraform-provider-auth0/pull/179))
- Adding GitHub connection scopes documentation ([#199](https://github.com/auth0/terraform-provider-auth0/pull/199))

## 0.30.3

FEATURES:

- `resource/auth0_connection`: Added support for connection metadata field ([#158](https://github.com/auth0/terraform-provider-auth0/pull/158))

## 0.30.2

BUG FIXES:

- `resource/auth0_tenant`: Fixed auth0 tenant flags so it only sends set values ([#144](https://github.com/auth0/terraform-provider-auth0/pull/144))
- `resource/auth0_connection`: Fixed missing options when importing a connection object ([#142](https://github.com/auth0/terraform-provider-auth0/pull/142))

NOTES:

- `resource/auth0_custom_domain`: Removed deprecated verification_method from custom domain resource ([#143](https://github.com/auth0/terraform-provider-auth0/pull/143))

## 0.30.1

BUG FIXES:

- `resource/auth0_client`: Fix conversion issue flattenAddons func in client resource ([#140](https://github.com/auth0/terraform-provider-auth0/pull/140))

## 0.30.0

FEATURES:

- `resource/auth0_custom_domain*`: Added support for creating external resources associated with self-managed certificates ([#118](https://github.com/auth0/terraform-provider-auth0/pull/118))
- `resource/auth0_log_stream`: [DXCDT-104] Added filters to log_stream resource ([#133](https://github.com/auth0/terraform-provider-auth0/pull/133))

BUG FIXES:

- `resource/auth0_log_stream`: Fixed serialization of log streams with http sink custom headers ([#120](https://github.com/auth0/terraform-provider-auth0/pull/120))

NOTES:

- Upgraded to terraform-plugin-sdk@v2 ([#121](https://github.com/auth0/terraform-provider-auth0/pull/121), [#122](https://github.com/auth0/terraform-provider-auth0/pull/122), [#126](https://github.com/auth0/terraform-provider-auth0/pull/126))

## 0.29.0

FEATURES:

- `data-source/auth0_tenant`: Added a new data source for a subset of a tenant's info ([#95](https://github.com/auth0/terraform-provider-auth0/pull/95))

BUG FIXES:

- `resource/*`: [DXCDT-80] Fixed surfaced errors on all resources after not ignoring them when setting resource data (
  [#106](https://github.com/auth0/terraform-provider-auth0/pull/106),
  [#104](https://github.com/auth0/terraform-provider-auth0/pull/104),
  [#105](https://github.com/auth0/terraform-provider-auth0/pull/105),
  [#94](https://github.com/auth0/terraform-provider-auth0/pull/94),
  [#97](https://github.com/auth0/terraform-provider-auth0/pull/97),
  [#101](https://github.com/auth0/terraform-provider-auth0/pull/101),
  [#113](https://github.com/auth0/terraform-provider-auth0/pull/113),
  [#112](https://github.com/auth0/terraform-provider-auth0/pull/112),
  [#111](https://github.com/auth0/terraform-provider-auth0/pull/111),
  [#110](https://github.com/auth0/terraform-provider-auth0/pull/110),
  [#114](https://github.com/auth0/terraform-provider-auth0/pull/114),
  [#109](https://github.com/auth0/terraform-provider-auth0/pull/109)
  )
- `resource/auth0_action`: Failed fast when action fails to build ([#107](https://github.com/auth0/terraform-provider-auth0/pull/107))

## 0.28.1

BUG FIXES:

- `resource/auth0_attack_protection`: Fix attack protection resource for PSaaS Tenants ([#86](https://github.com/auth0/terraform-provider-auth0/pull/86))

## 0.28.0

FEATURES:

- `resource/auth0_attack_protection`: Added Attack Protection Management Resource ([#77](https://github.com/auth0/terraform-provider-auth0/pull/77))

ENHANCEMENTS:

- `resource/auth0_connection`: Added ShowAsButton option for enterprise connections ([#80](https://github.com/auth0/terraform-provider-auth0/pull/80))

BUG FIXES:

- `resource/auth0_tenant`: Wiring `default_redirection_uri` parameter in 'auth0_tenant' into Auth0 API call ([#71](https://github.com/auth0/terraform-provider-auth0/pull/71))
- `resource/auth0_client`: Mark signing_keys as sensitive ([#72](https://github.com/auth0/terraform-provider-auth0/pull/72))

## 0.27.1

ENHANCEMENTS:

- Added Signing Keys to client resources ([#66](https://github.com/auth0/terraform-provider-auth0/pull/66))
- Update documentation to include missing resources and show how to import each resource ([#67](https://github.com/auth0/terraform-provider-auth0/pull/67))

## 0.27.0

ENHANCEMENTS:

- Added ability to authenticate with [management API tokens](https://auth0.com/docs/secure/tokens/access-tokens/management-api-access-tokens) ([#487](https://github.com/alexkappa/terraform-provider-auth0/pull/487))
- Added client data source ([#511](https://github.com/alexkappa/terraform-provider-auth0/pull/511))
- Added global client data source ([#512](https://github.com/alexkappa/terraform-provider-auth0/pull/512))

NOTES:

- Added reference to `initiate_login_uri` property in client documentation ([#513](https://github.com/alexkappa/terraform-provider-auth0/pull/513))

## Previous History

This project is a continuation of [alexkappa/terraform-provider-auth0](https://github.com/alexkappa/terraform-provider-auth0), to view the previous change history, please see that [repo's changelog](https://github.com/alexkappa/terraform-provider-auth0/blob/master/CHANGELOG.md).
