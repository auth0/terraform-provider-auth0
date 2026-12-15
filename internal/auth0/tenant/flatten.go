package tenant

import (
	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/value"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/commons"
)

func flattenTenant(data *schema.ResourceData, tenant *management.Tenant) error {
	if tenant == nil {
		return nil
	}

	sessionLifetime := sessionLifetimeDefault
	if tenant.SessionLifetime != nil {
		sessionLifetime = *tenant.SessionLifetime
	}
	idleSessionLifetime := idleSessionLifetimeDefault
	if tenant.IdleSessionLifetime != nil {
		idleSessionLifetime = *tenant.IdleSessionLifetime
	}
	ephemeralSessionLifetime := ephemeralSessionLifetimeDefault
	if tenant.EphemeralSessionLifetime != nil {
		ephemeralSessionLifetime = *tenant.EphemeralSessionLifetime
	}
	idleEphemeralSessionLifetime := idleEphemeralSessionLifetimeDefault
	if tenant.IdleEphemeralSessionLifetime != nil {
		idleEphemeralSessionLifetime = *tenant.IdleEphemeralSessionLifetime
	}

	result := multierror.Append(
		data.Set("default_audience", tenant.GetDefaultAudience()),
		data.Set("default_directory", tenant.GetDefaultDirectory()),
		data.Set("default_redirection_uri", tenant.GetDefaultRedirectionURI()),
		data.Set("friendly_name", tenant.GetFriendlyName()),
		data.Set("picture_url", tenant.GetPictureURL()),
		data.Set("support_email", tenant.GetSupportEmail()),
		data.Set("support_url", tenant.GetSupportURL()),
		data.Set("allowed_logout_urls", tenant.GetAllowedLogoutURLs()),
		data.Set("session_lifetime", sessionLifetime),
		data.Set("idle_session_lifetime", idleSessionLifetime),
		data.Set("ephemeral_session_lifetime", ephemeralSessionLifetime),
		data.Set("idle_ephemeral_session_lifetime", idleEphemeralSessionLifetime),
		data.Set("sandbox_version", tenant.GetSandboxVersion()),
		data.Set("enabled_locales", tenant.GetEnabledLocales()),
		data.Set("flags", flattenTenantFlags(tenant.GetFlags())),
		data.Set("session_cookie", flattenTenantSessionCookie(tenant.GetSessionCookie())),
		data.Set("sessions", flattenTenantSessions(tenant.GetSessions())),
		data.Set("oidc_logout", flattenTenantOidcLogout(tenant.GetOIDCLogout())),
		data.Set("allow_organization_name_in_authentication_api", tenant.GetAllowOrgNameInAuthAPI()),
		data.Set("customize_mfa_in_postlogin_action", tenant.GetCustomizeMFAInPostLoginAction()),
		data.Set("pushed_authorization_requests_supported", tenant.GetPushedAuthorizationRequestsSupported()),
		data.Set("mtls", flattenMTLSConfiguration(tenant.GetMTLS())),
		data.Set("error_page", flattenErrorPageConfiguration(tenant.GetErrorPage())),
		data.Set("default_token_quota", flattenDefaultTokenQuota(tenant.GetDefaultTokenQuota())),
		data.Set("skip_non_verifiable_callback_uri_confirmation_prompt", value.BoolPtrToString(tenant.SkipNonVerifiableCallbackURIConfirmationPrompt)),
		data.Set("phone_consolidated_experience", tenant.GetPhoneConsolidatedExperience()),
		data.Set("client_id_metadata_document_supported", tenant.GetClientIDMetadataDocumentSupported()),
		data.Set("client_id_metadata_document_dynamic_registration_supported", tenant.GetClientIDMetadataDocumentDynamicRegistrationSupported()),
		data.Set("resource_parameter_profile", tenant.GetResourceParameterProfile()),
		data.Set("dynamic_client_registration_security_mode", tenant.GetDynamicClientRegistrationSecurityMode()),
		data.Set("country_codes", flattenTenantCountryCodes(tenant.CountryCodes)),
	)

	if tenant.GetACRValuesSupported() == nil {
		result = multierror.Append(result,
			data.Set("disable_acr_values_supported", true),
			data.Set("acr_values_supported", nil),
		)
	} else {
		result = multierror.Append(result,
			data.Set("acr_values_supported", tenant.GetACRValuesSupported()),
			data.Set("disable_acr_values_supported", false),
		)
	}

	return result.ErrorOrNil()
}

func flattenTenantFlags(flags *management.TenantFlags) []interface{} {
	if flags == nil {
		return nil
	}

	m := make(map[string]interface{})
	// Set explicitly on nil as backend and Go defaults differ.
	if flags.EnableClientConnections != nil {
		m["enable_client_connections"] = *flags.EnableClientConnections
	} else {
		m["enable_client_connections"] = enableClientConnectionsDefault
	}
	if flags.EnablePipeline2 != nil {
		m["enable_pipeline2"] = *flags.EnablePipeline2
	} else {
		m["enable_pipeline2"] = enablePipeline2Default
	}
	if flags.DisableManagementAPISMSObfuscation != nil {
		m["disable_management_api_sms_obfuscation"] = *flags.DisableManagementAPISMSObfuscation
	} else {
		m["disable_management_api_sms_obfuscation"] = disableManagementAPISMSObfuscationDefault
	}
	m["enable_apis_section"] = flags.EnableAPIsSection
	m["enable_dynamic_client_registration"] = flags.EnableDynamicClientRegistration
	m["enable_custom_domain_in_emails"] = flags.EnableCustomDomainInEmails
	m["enable_sso"] = flags.EnableSSO
	m["enable_legacy_logs_search_v2"] = flags.EnableLegacyLogsSearchV2
	m["disable_clickjack_protection_headers"] = flags.DisableClickjackProtectionHeaders
	m["enable_public_signup_user_exists_error"] = flags.EnablePublicSignupUserExistsError
	m["use_scope_descriptions_for_consent"] = flags.UseScopeDescriptionsForConsent
	m["allow_legacy_delegation_grant_types"] = flags.AllowLegacyDelegationGrantTypes
	m["allow_legacy_ro_grant_types"] = flags.AllowLegacyROGrantTypes
	m["allow_legacy_tokeninfo_endpoint"] = flags.AllowLegacyTokenInfoEndpoint
	m["enable_legacy_profile"] = flags.EnableLegacyProfile
	m["enable_idtoken_api2"] = flags.EnableIDTokenAPI2
	m["no_disclose_enterprise_connections"] = flags.NoDisclosureEnterpriseConnections
	m["enable_adfs_waad_email_verification"] = flags.EnableADFSWAADEmailVerification
	m["revoke_refresh_token_grant"] = flags.RevokeRefreshTokenGrant
	m["dashboard_log_streams_next"] = flags.DashboardLogStreams
	m["dashboard_insights_view"] = flags.DashboardInsightsView
	m["disable_fields_map_fix"] = flags.DisableFieldsMapFix
	m["mfa_show_factor_list_on_enrollment"] = flags.MFAShowFactorListOnEnrollment
	m["remove_alg_from_jwks"] = flags.RemoveAlgFromJWKS

	return []interface{}{m}
}

func flattenTenantSessionCookie(sessionCookie *management.TenantSessionCookie) []interface{} {
	m := make(map[string]interface{})
	m["mode"] = sessionCookie.GetMode()

	return []interface{}{m}
}

func flattenTenantSessions(sessions *management.TenantSessions) []interface{} {
	m := make(map[string]interface{})
	if sessions != nil && sessions.OIDCLogoutPromptEnabled != nil {
		m["oidc_logout_prompt_enabled"] = *sessions.OIDCLogoutPromptEnabled
	} else {
		m["oidc_logout_prompt_enabled"] = oidcLogoutPromptEnabledDefault
	}
	// Only emit the anonymous block when the API actually returns it, so an unset
	// block does not appear as phantom state on an Optional-only nested block.
	if sessions != nil && sessions.Anonymous != nil {
		m["anonymous"] = flattenTenantSessionsAnonymous(sessions.Anonymous)
	}
	return []interface{}{m}
}

func flattenTenantSessionsAnonymous(anonymous *management.TenantSessionsAnonymous) []interface{} {
	return []interface{}{
		map[string]interface{}{
			"lifetime_in_minutes": anonymous.GetLifetimeInMinutes(),
			"activate_cookie":     anonymous.GetActivateCookie(),
		},
	}
}

func flattenTenantOidcLogout(oidcLogout *management.TenantOIDCLogout) []interface{} {
	// The effective value depends on the tenant when the API doesn't return one, so it
	// can't be defaulted here: that would hide the diff and the value would never be sent.
	if oidcLogout == nil || oidcLogout.OIDCResourceProviderLogoutEndSessionEndpointDiscovery == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"rp_logout_end_session_endpoint_discovery": *oidcLogout.OIDCResourceProviderLogoutEndSessionEndpointDiscovery,
		},
	}
}

func flattenMTLSConfiguration(mtls *management.TenantMTLSConfiguration) []interface{} {
	m := make(map[string]interface{})
	if mtls == nil {
		m["disable"] = true
	} else {
		m["enable_endpoint_aliases"] = mtls.EnableEndpointAliases
	}

	return []interface{}{m}
}

func flattenErrorPageConfiguration(errorPage *management.TenantErrorPage) []interface{} {
	if errorPage == nil {
		return nil
	}

	m := make(map[string]interface{})

	m["html"] = errorPage.GetHTML()
	m["show_log_link"] = errorPage.GetShowLogLink()
	m["url"] = errorPage.GetURL()

	return []interface{}{m}
}

func flattenTenantCountryCodes(countryCodes *management.TenantCountryCodes) []interface{} {
	if countryCodes == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"list": countryCodes.List,
			"mode": countryCodes.Mode,
		},
	}
}

func flattenDefaultTokenQuota(defaultTokenQuota *management.TenantDefaultTokenQuota) []interface{} {
	if defaultTokenQuota == nil {
		return nil
	}

	m := make(map[string]interface{})

	if defaultTokenQuota.Clients != nil {
		m["clients"] = commons.FlattenTokenQuota(defaultTokenQuota.Clients)
	}

	if defaultTokenQuota.Organizations != nil {
		m["organizations"] = commons.FlattenTokenQuota(defaultTokenQuota.Organizations)
	}

	return []interface{}{m}
}
