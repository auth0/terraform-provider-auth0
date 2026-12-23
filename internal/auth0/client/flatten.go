package client

import (
	"context"
	"fmt"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/commons"
	"github.com/auth0/terraform-provider-auth0/internal/value"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"

	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const timeRFC3339WithMilliseconds = "2006-01-02T15:04:05.000Z07:00"

func flattenClientAnonymousSessions(anonymousSessions *management.ClientAnonymousSessions) []interface{} {
	if anonymousSessions == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"active": anonymousSessions.GetActive(),
		},
	}
}

// flattenClientOIDCSupport reads raw pointers instead of getters, because the API only returns the object
// for OIDC conformant clients. A nil object is flattened to an empty block.
func flattenClientOIDCSupport(oidcSupport *management.ClientOIDCSupport) []interface{} {
	if oidcSupport == nil || oidcSupport.IsAllowed == nil {
		return nil
	}

	flattened := map[string]interface{}{
		"is_allowed": *oidcSupport.IsAllowed,
	}
	if oidcSupport.AllowAllScopes != nil && *oidcSupport.AllowAllScopes {
		flattened["allow_all_scopes"] = true
	}
	if oidcSupport.AllowedScopes != nil && len(*oidcSupport.AllowedScopes) > 0 {
		scopes := make([]interface{}, 0, len(*oidcSupport.AllowedScopes))
		for _, scope := range *oidcSupport.AllowedScopes {
			scopes = append(scopes, scope)
		}
		flattened["allowed_scopes"] = scopes
	}

	return []interface{}{flattened}
}

func flattenCustomSocialConfiguration(customSocial *management.ClientNativeSocialLogin) []interface{} {
	if customSocial == nil {
		return nil
	}

	m := map[string]interface{}{
		"apple": []interface{}{
			map[string]interface{}{
				"enabled": customSocial.GetApple().GetEnabled(),
			},
		},
		"facebook": []interface{}{
			map[string]interface{}{
				"enabled": customSocial.GetFacebook().GetEnabled(),
			},
		},
		"google": []interface{}{
			map[string]interface{}{
				"enabled": customSocial.GetGoogle().GetEnabled(),
			},
		},
	}

	return []interface{}{m}
}

func flattenClientJwtConfiguration(jwt *management.ClientJWTConfiguration) []interface{} {
	if jwt == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"lifetime_in_seconds": jwt.GetLifetimeInSeconds(),
			"secret_encoded":      jwt.GetSecretEncoded(),
			"scopes":              jwt.GetScopes(),
			"alg":                 jwt.GetAlgorithm(),
		},
	}
}

func flattenClientRefreshTokenConfiguration(refreshToken *management.ClientRefreshToken) []interface{} {
	if refreshToken == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"rotation_type":                refreshToken.GetRotationType(),
			"expiration_type":              refreshToken.GetExpirationType(),
			"leeway":                       refreshToken.GetLeeway(),
			"token_lifetime":               refreshToken.GetTokenLifetime(),
			"infinite_token_lifetime":      refreshToken.GetInfiniteTokenLifetime(),
			"infinite_idle_token_lifetime": refreshToken.GetInfiniteIdleTokenLifetime(),
			"idle_token_lifetime":          refreshToken.GetIdleTokenLifetime(),
			"policies":                     flattenRefreshTokenPolicies(refreshToken.GetPolicies()),
		},
	}
}

func flattenRefreshTokenPolicies(policies []management.ClientRefreshTokenPolicy) []interface{} {
	var result []interface{}

	for _, policy := range policies {
		result = append(result, map[string]interface{}{
			"audience": policy.GetAudience(),
			"scope":    policy.GetScope(),
		})
	}

	return result
}

// TODO(major): Replace OIDCBackchannelLogout with OIDCLogout when releasing v2.
//
//nolint:staticcheck // SA1019 — OIDCBackchannelLogout is deprecated, retained for backward compatibility.
func flattenOIDCBackchannelURLs(backchannelLogout *management.OIDCBackchannelLogout, logout *management.OIDCLogout) []string {
	if logout != nil {
		return nil
	}
	return backchannelLogout.GetBackChannelLogoutURLs()
}

func flattenOIDCLogout(oidcLogout *management.OIDCLogout) []interface{} {
	if oidcLogout == nil {
		return nil
	}

	flattened := map[string]interface{}{
		"backchannel_logout_urls": oidcLogout.GetBackChannelLogoutURLs(),
		"backchannel_logout_initiators": flattenBackChannelLogoutInitiators(
			oidcLogout.GetBackChannelLogoutInitiators(),
		),
		"backchannel_logout_session_metadata": flattenBackChannelLogoutSessionMetadata(
			oidcLogout.GetBackChannelLogoutSessionMetadata(),
		),
	}

	return []interface{}{
		flattened,
	}
}
func flattenBackChannelLogoutInitiators(initiators *management.BackChannelLogoutInitiators) []interface{} {
	if initiators == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"mode":                initiators.GetMode(),
			"selected_initiators": initiators.GetSelectedInitiators(),
		},
	}
}

func flattenBackChannelLogoutSessionMetadata(metadata *management.BackChannelLogoutSessionMetadata) []interface{} {
	if metadata == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"include": metadata.GetInclude(),
		},
	}
}

func flattenClientMobile(mobile *management.ClientMobile) []interface{} {
	if mobile == nil {
		return nil
	}

	m := map[string]interface{}{
		"android": nil,
		"ios":     nil,
	}

	if mobile.GetAndroid() != nil {
		m["android"] = []interface{}{
			map[string]interface{}{
				"app_package_name":         mobile.GetAndroid().GetAppPackageName(),
				"sha256_cert_fingerprints": mobile.GetAndroid().GetKeyHashes(),
			},
		}
	}

	if mobile.GetIOS() != nil {
		m["ios"] = []interface{}{
			map[string]interface{}{
				"team_id":               mobile.GetIOS().GetTeamID(),
				"app_bundle_identifier": mobile.GetIOS().GetAppID(),
			},
		}
	}

	return []interface{}{m}
}

func flattenClientAddons(addons *management.ClientAddons) []interface{} {
	if addons == nil {
		return nil
	}

	m := map[string]interface{}{
		"aws":                    flattenClientAddonAWS(addons.GetAWS()),
		"azure_blob":             flattenClientAddonAzureBlob(addons.GetAzureBlob()),
		"azure_sb":               flattenClientAddonAzureSB(addons.GetAzureSB()),
		"rms":                    flattenClientAddonRMS(addons.GetRMS()),
		"mscrm":                  flattenClientAddonMSCRM(addons.GetMSCRM()),
		"slack":                  flattenClientAddonSlack(addons.GetSlack()),
		"sentry":                 flattenClientAddonSentry(addons.GetSentry()),
		"echosign":               flattenClientAddonEchoSign(addons.GetEchoSign()),
		"egnyte":                 flattenClientAddonEgnyte(addons.GetEgnyte()),
		"firebase":               flattenClientAddonFirebase(addons.GetFirebase()),
		"newrelic":               flattenClientAddonNewRelic(addons.GetNewRelic()),
		"office365":              flattenClientAddonOffice365(addons.GetOffice365()),
		"salesforce":             flattenClientAddonSalesforce(addons.GetSalesforce()),
		"salesforce_api":         flattenClientAddonSalesforceAPI(addons.GetSalesforceAPI()),
		"salesforce_sandbox_api": flattenClientAddonSalesforceSandboxAPI(addons.GetSalesforceSandboxAPI()),
		"layer":                  flattenClientAddonLayer(addons.GetLayer()),
		"sap_api":                flattenClientAddonSAPAPI(addons.GetSAPAPI()),
		"sharepoint":             flattenClientAddonSharePoint(addons.GetSharePoint()),
		"springcm":               flattenClientAddonSpringCM(addons.GetSpringCM()),
		"wams":                   flattenClientAddonWAMS(addons.GetWAMS()),
		"zendesk":                flattenClientAddonZendesk(addons.GetZendesk()),
		"zoom":                   flattenClientAddonZoom(addons.GetZoom()),
		"sso_integration":        flattenClientAddonSSOIntegration(addons.GetSSOIntegration()),
		"samlp":                  flattenClientAddonSAML2(addons.GetSAML2()),
	}

	if addons.GetBox() != nil {
		m["box"] = []interface{}{map[string]interface{}{}}
	}

	if addons.GetCloudBees() != nil {
		m["cloudbees"] = []interface{}{map[string]interface{}{}}
	}

	if addons.GetConcur() != nil {
		m["concur"] = []interface{}{map[string]interface{}{}}
	}

	if addons.GetDropbox() != nil {
		m["dropbox"] = []interface{}{map[string]interface{}{}}
	}

	if addons.GetWSFED() != nil {
		m["wsfed"] = []interface{}{map[string]interface{}{}}
	}

	return []interface{}{m}
}

func flattenClientAddonAWS(addon *management.AWSClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"principal":           addon.GetPrincipal(),
			"role":                addon.GetRole(),
			"lifetime_in_seconds": addon.GetLifetimeInSeconds(),
		},
	}
}

func flattenClientAddonAzureBlob(addon *management.AzureBlobClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"account_name":       addon.GetAccountName(),
			"storage_access_key": addon.GetStorageAccessKey(),
			"container_name":     addon.GetContainerName(),
			"blob_name":          addon.GetBlobName(),
			"expiration":         addon.GetExpiration(),
			"signed_identifier":  addon.GetSignedIdentifier(),
			"blob_read":          addon.GetBlobRead(),
			"blob_write":         addon.GetBlobWrite(),
			"blob_delete":        addon.GetBlobDelete(),
			"container_read":     addon.GetContainerRead(),
			"container_write":    addon.GetContainerWrite(),
			"container_delete":   addon.GetContainerDelete(),
			"container_list":     addon.GetContainerList(),
		},
	}
}

func flattenClientAddonAzureSB(addon *management.AzureSBClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"namespace":    addon.GetNamespace(),
			"sas_key_name": addon.GetSASKeyName(),
			"sas_key":      addon.GetSASKey(),
			"entity_path":  addon.GetEntityPath(),
			"expiration":   addon.GetExpiration(),
		},
	}
}

func flattenClientAddonRMS(addon *management.RMSClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"url": addon.GetURL(),
		},
	}
}

func flattenClientAddonMSCRM(addon *management.MSCRMClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"url": addon.GetURL(),
		},
	}
}

func flattenClientAddonSlack(addon *management.SlackClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"team": addon.GetTeam(),
		},
	}
}

func flattenClientAddonSentry(addon *management.SentryClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"org_slug": addon.GetOrgSlug(),
			"base_url": addon.GetBaseURL(),
		},
	}
}

func flattenClientAddonEchoSign(addon *management.EchoSignClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"domain": addon.GetDomain(),
		},
	}
}

func flattenClientAddonEgnyte(addon *management.EgnyteClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"domain": addon.GetDomain(),
		},
	}
}

func flattenClientAddonFirebase(addon *management.FirebaseClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"secret":              addon.GetSecret(),
			"private_key_id":      addon.GetPrivateKeyID(),
			"private_key":         addon.GetPrivateKey(),
			"client_email":        addon.GetClientEmail(),
			"lifetime_in_seconds": addon.GetLifetimeInSeconds(),
		},
	}
}

func flattenClientAddonNewRelic(addon *management.NewRelicClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"account": addon.GetAccount(),
		},
	}
}

func flattenClientAddonOffice365(addon *management.Office365ClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"domain":     addon.GetDomain(),
			"connection": addon.GetConnection(),
		},
	}
}

func flattenClientAddonSalesforce(addon *management.SalesforceClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"entity_id": addon.GetEntityID(),
		},
	}
}

func flattenClientAddonSalesforceAPI(addon *management.SalesforceAPIClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"client_id":             addon.GetClientID(),
			"principal":             addon.GetPrincipal(),
			"community_name":        addon.GetCommunityName(),
			"community_url_section": addon.GetCommunityURLSection(),
		},
	}
}

func flattenClientAddonSalesforceSandboxAPI(addon *management.SalesforceSandboxAPIClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"client_id":             addon.GetClientID(),
			"principal":             addon.GetPrincipal(),
			"community_name":        addon.GetCommunityName(),
			"community_url_section": addon.GetCommunityURLSection(),
		},
	}
}

func flattenClientAddonLayer(addon *management.LayerClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"provider_id": addon.GetProviderID(),
			"key_id":      addon.GetKeyID(),
			"private_key": addon.GetPrivateKey(),
			"principal":   addon.GetPrincipal(),
			"expiration":  addon.GetExpiration(),
		},
	}
}

func flattenClientAddonSAPAPI(addon *management.SAPAPIClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"client_id":              addon.GetClientID(),
			"username_attribute":     addon.GetUsernameAttribute(),
			"token_endpoint_url":     addon.GetTokenEndpointURL(),
			"scope":                  addon.GetScope(),
			"service_password":       addon.GetServicePassword(),
			"name_identifier_format": addon.GetNameIdentifierFormat(),
		},
	}
}

func flattenClientAddonSharePoint(addon *management.SharePointClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"url":          addon.GetURL(),
			"external_url": addon.GetExternalURL(),
		},
	}
}

func flattenClientAddonSpringCM(addon *management.SpringCMClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"acs_url": addon.GetACSURL(),
		},
	}
}

func flattenClientAddonWAMS(addon *management.WAMSClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"master_key": addon.GetMasterkey(),
		},
	}
}

func flattenClientAddonZendesk(addon *management.ZendeskClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"account_name": addon.GetAccountName(),
		},
	}
}

func flattenClientAddonZoom(addon *management.ZoomClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"account": addon.GetAccount(),
		},
	}
}

func flattenClientAddonSSOIntegration(addon *management.SSOIntegrationClientAddon) []interface{} {
	if addon == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"name":    addon.GetName(),
			"version": addon.GetVersion(),
		},
	}
}

func flattenClientAddonSAML2(addon *management.SAML2ClientAddon) []interface{} {
	// Return nil when samlp is absent from the API response. An empty samlp
	// addon (i.e. "samlp":{}) is still processed to avoid state drift.
	if addon == nil {
		return nil
	}

	var logout interface{}

	if addon.GetLogout() != nil {
		logout = []interface{}{
			map[string]interface{}{
				"callback":    addon.GetLogout().GetCallback(),
				"slo_enabled": addon.GetLogout().GetSLOEnabled(),
			},
		}
	}

	var flexibleMappingsMap string

	if len(addon.GetMappings()) == 0 {
		flexibleMappingsMap, _ = structure.FlattenJsonToString(addon.GetFlexibleMappings())
	}

	flatSaml := map[string]interface{}{
		"logout":            logout,
		"flexible_mappings": flexibleMappingsMap,
		// Scalar(non-block) list and set backend defaults must be populated when nil,
		// else will be overwritten by [] and {}.
		"mappings":               getNonNilValueOrDefault(addon.Mappings, samlDefault.mappings),
		"name_identifier_probes": getNonNilValueOrDefault(addon.NameIdentifierProbes, samlDefault.nameIdentifierProbes),
		// Non-zero bool and int backend defaults must be populated when nil,
		// else will be overwritten by Go defaults on imported resources.
		"create_upn_claim":                   getNonNilValueOrDefault(addon.CreateUPNClaim, samlDefault.createUPNClaim),
		"passthrough_claims_with_no_mapping": getNonNilValueOrDefault(addon.PassthroughClaimsWithNoMapping, samlDefault.passthroughClaimsWithNoMapping),
		"map_identities":                     getNonNilValueOrDefault(addon.MapIdentities, samlDefault.mapIdentities),
		"typed_attributes":                   getNonNilValueOrDefault(addon.TypedAttributes, samlDefault.typedAttributes),
		"include_attribute_name_format":      getNonNilValueOrDefault(addon.IncludeAttributeNameFormat, samlDefault.includeAttributeNameFormat),
		"lifetime_in_seconds":                getNonNilValueOrDefault(addon.LifetimeInSeconds, samlDefault.lifetimeInSeconds),
	}

	// String fields are only populated when non-nil; Terraform treats absent
	// strings as null which matches the API's omission behavior in response.
	if addon.Audience != nil {
		flatSaml["audience"] = *addon.Audience
	}
	if addon.Issuer != nil {
		flatSaml["issuer"] = *addon.Issuer
	}
	if addon.Destination != nil {
		flatSaml["destination"] = *addon.Destination
	}
	if addon.AuthnContextClassRef != nil {
		flatSaml["authn_context_class_ref"] = *addon.AuthnContextClassRef
	}
	if addon.Binding != nil {
		flatSaml["binding"] = *addon.Binding
	}
	if addon.SigningCert != nil {
		flatSaml["signing_cert"] = *addon.SigningCert
	}
	if addon.Recipient != nil {
		flatSaml["recipient"] = *addon.Recipient
	}
	if addon.SignatureAlgorithm != nil {
		flatSaml["signature_algorithm"] = *addon.SignatureAlgorithm
	}
	if addon.DigestAlgorithm != nil {
		flatSaml["digest_algorithm"] = *addon.DigestAlgorithm
	}
	if addon.NameIdentifierFormat != nil {
		flatSaml["name_identifier_format"] = *addon.NameIdentifierFormat
	}
	if addon.MapUnknownClaimsAsIs != nil {
		flatSaml["map_unknown_claims_as_is"] = *addon.MapUnknownClaimsAsIs
	}
	if addon.SignResponse != nil {
		flatSaml["sign_response"] = *addon.SignResponse
	}

	return []interface{}{flatSaml}
}

// getNonNilValueOrDefault returns the dereferenced value if the pointer is non-nil, otherwise returns the provided default value.
func getNonNilValueOrDefault[T any](value *T, defaultValue T) T {
	if value != nil {
		return *value
	}
	return defaultValue
}

func flattenDefaultOrganization(defaultOrganization *management.ClientDefaultOrganization) []interface{} {
	do := make(map[string]interface{})

	if defaultOrganization == nil {
		do["disable"] = true
	} else {
		do["flows"] = defaultOrganization.GetFlows()
		do["organization_id"] = defaultOrganization.GetOrganizationID()
	}

	return []interface{}{do}
}

func flattenTokenExchange(tokenExchange *management.ClientTokenExchange) []interface{} {
	if tokenExchange == nil {
		return nil
	}
	t := map[string]interface{}{
		"allow_any_profile_of_type": tokenExchange.AllowAnyProfileOfType,
	}
	return []interface{}{t}
}

func flattenB2BIntegrationConfiguration(b2b *management.B2BIntegrationConfiguration) []interface{} {
	if b2b == nil {
		return nil
	}
	m := map[string]interface{}{
		"integration_type": b2b.GetIntegrationType(),
		"sso_profiles":     b2b.GetSSOProfiles(),
	}
	return []interface{}{m}
}

// flattenCreateOnlyAuthenticationMethods flattens the client authentication methods that the auth0_client
// resource manages. The other methods belong to the auth0_client_credentials resource.
func flattenCreateOnlyAuthenticationMethods(authMethods *management.ClientAuthenticationMethods) []interface{} {
	workloadFederation := flattenWorkloadFederation(authMethods.GetWorkloadFederation())
	if workloadFederation == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"workload_federation": workloadFederation,
		},
	}
}

func flattenWorkloadFederation(workloadFederation *management.WorkloadFederation) []interface{} {
	if workloadFederation == nil {
		return nil
	}

	rules := make([]interface{}, 0, len(workloadFederation.GetRules()))
	for _, rule := range workloadFederation.GetRules() {
		rules = append(rules, map[string]interface{}{
			"claim":   rule.GetClaim(),
			"pattern": rule.GetPattern(),
		})
	}

	return []interface{}{
		map[string]interface{}{
			"issuer_id": workloadFederation.GetIssuerID(),
			"rules":     rules,
		},
	}
}

func flattenClient(data *schema.ResourceData, client *management.Client) error {
	result := multierror.Append(
		data.Set("client_id", client.GetClientID()),
		data.Set("client_aliases", client.GetClientAliases()),
		data.Set("name", client.GetName()),
		data.Set("description", client.GetDescription()),
		data.Set("app_type", client.GetAppType()),
		data.Set("logo_uri", client.GetLogoURI()),
		data.Set("is_first_party", client.GetIsFirstParty()),
		data.Set("is_token_endpoint_ip_header_trusted", client.GetIsTokenEndpointIPHeaderTrusted()),
		data.Set("oidc_conformant", client.GetOIDCConformant()),
		data.Set("callbacks", client.GetCallbacks()),
		data.Set("allowed_logout_urls", client.GetAllowedLogoutURLs()),
		data.Set("allowed_origins", client.GetAllowedOrigins()),
		data.Set("allowed_clients", client.GetAllowedClients()),
		data.Set("grant_types", client.GetGrantTypes()),
		data.Set("async_approval_notification_channels", client.GetAsyncApprovalNotificationChannels()),
		data.Set("agent_id", client.GetAgentID()),
		data.Set("organization_usage", client.GetOrganizationUsage()),
		data.Set("organization_require_behavior", client.GetOrganizationRequireBehavior()),
		data.Set("organization_discovery_methods", client.GetOrganizationDiscoveryMethods()),
		data.Set("web_origins", client.GetWebOrigins()),
		data.Set("sso", client.GetSSO()),
		data.Set("sso_disabled", client.GetSSODisabled()),
		data.Set("cross_origin_auth", client.GetCrossOriginAuth()),
		data.Set("cross_origin_loc", client.GetCrossOriginLocation()),
		data.Set("custom_login_page_on", client.GetCustomLoginPageOn()),
		data.Set("custom_login_page", client.GetCustomLoginPage()),
		data.Set("form_template", client.GetFormTemplate()),
		data.Set("native_social_login", flattenCustomSocialConfiguration(client.GetNativeSocialLogin())),
		data.Set("anonymous_sessions", flattenClientAnonymousSessions(client.GetAnonymousSessions())),
		data.Set("oidc_support", flattenClientOIDCSupport(client.GetOIDCSupport())),
		data.Set("jwt_configuration", flattenClientJwtConfiguration(client.GetJWTConfiguration())),
		data.Set("refresh_token", flattenClientRefreshTokenConfiguration(client.GetRefreshToken())),
		data.Set("addons", flattenClientAddons(client.GetAddons())),
		data.Set("mobile", flattenClientMobile(client.GetMobile())),
		data.Set("initiate_login_uri", client.GetInitiateLoginURI()),
		data.Set("signing_keys", client.SigningKeys),
		data.Set("client_metadata", client.GetClientMetadata()),
		data.Set("oidc_backchannel_logout_urls", flattenOIDCBackchannelURLs(client.GetOIDCBackchannelLogout(), client.GetOIDCLogout())),
		data.Set("oidc_logout", flattenOIDCLogout(client.GetOIDCLogout())),
		data.Set("require_pushed_authorization_requests", client.GetRequirePushedAuthorizationRequests()),
		data.Set("default_organization", flattenDefaultOrganization(client.GetDefaultOrganization())),
		data.Set("token_exchange", flattenTokenExchange(client.GetTokenExchange())),
		data.Set("require_proof_of_possession", client.GetRequireProofOfPossession()),
		data.Set("compliance_level", client.GetComplianceLevel()),
		data.Set("third_party_security_mode", client.GetThirdPartySecurityMode()),
		data.Set("redirection_policy", client.GetRedirectionPolicy()),
		data.Set("session_transfer", flattenSessionTransfer(client.GetSessionTransfer())),
		data.Set("fedcm_login", flattenFedCMLogin(client.GetFedCMLogin())),
		data.Set("google_account_linking", flattenClientGoogleAccountLinking(client.GetGoogleAccountLinking())),
		data.Set("identity_assertion_authorization_grant", flattenClientIdentityAssertionAuthorizationGrant(client.GetIdentityAssertionAuthorizationGrant())),
		data.Set("token_quota", commons.FlattenTokenQuota(client.GetTokenQuota())),
		data.Set("resource_server_identifier", client.GetResourceServerIdentifier()),
		data.Set("skip_non_verifiable_callback_uri_confirmation_prompt",
			value.BoolPtrToString(client.SkipNonVerifiableCallbackURIConfirmationPrompt)),
		data.Set("express_configuration", flattenExpressConfiguration(client.GetExpressConfiguration())),
		data.Set("external_client_id", client.GetExternalClientID()),
		data.Set("external_metadata_type", client.GetExternalMetadataType()),
		data.Set("external_metadata_created_by", client.GetExternalMetadataCreatedBy()),
		data.Set("external_metadata_status", client.GetExternalMetadataStatus()),
		data.Set("jwks_uri", client.GetJwksURI()),
		data.Set("my_organization_configuration", flattenMyOrganizationConfiguration(client.GetMyOrganizationConfiguration())),
		data.Set("b2b_integration_configuration", flattenB2BIntegrationConfiguration(client.GetB2BIntegrationConfiguration())),
		data.Set("client_authentication_methods", flattenCreateOnlyAuthenticationMethods(client.GetClientAuthenticationMethods())),
	)

	if client.EncryptionKey != nil && len(*client.EncryptionKey) == 0 {
		result = multierror.Append(result, data.Set("encryption_key", client.GetEncryptionKey()))
	}

	return result.ErrorOrNil()
}

func flattenSessionTransfer(sessionTransfer *management.SessionTransfer) []interface{} {
	if sessionTransfer == nil {
		return nil
	}

	t := map[string]interface{}{
		"can_create_session_transfer_token": sessionTransfer.GetCanCreateSessionTransferToken(),
		"allowed_authentication_methods":    sessionTransfer.GetAllowedAuthenticationMethods(),
		"enforce_device_binding":            sessionTransfer.GetEnforceDeviceBinding(),
		"allow_refresh_token":               sessionTransfer.GetAllowRefreshToken(),
		"enforce_online_refresh_tokens":     sessionTransfer.GetEnforceOnlineRefreshTokens(),
		"enforce_cascade_revocation":        sessionTransfer.GetEnforceCascadeRevocation(),
		"delegation":                        flattenSessionTransferDelegation(sessionTransfer.GetDelegation()),
	}

	return []interface{}{
		t,
	}
}

func flattenSessionTransferDelegation(delegation *management.SessionTransferDelegation) []interface{} {
	if delegation == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"allow_delegated_access": delegation.GetAllowDelegatedAccess(),
			"enforce_device_binding": delegation.GetEnforceDeviceBinding(),
		},
	}
}

func flattenFedCMLogin(fedcmLogin *management.FedCMLogin) []interface{} {
	if fedcmLogin == nil {
		return nil
	}

	m := map[string]interface{}{
		"google": flattenFedCMLoginGoogle(fedcmLogin.GetGoogle()),
	}

	return []interface{}{m}
}

func flattenFedCMLoginGoogle(google *management.FedCMLoginGoogle) []interface{} {
	if google == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"is_enabled": google.GetIsEnabled(),
		},
	}
}

func flattenClientGoogleAccountLinking(linking *management.ClientGoogleAccountLinking) []interface{} {
	if linking == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"allow_streamlined_linking": linking.GetAllowStreamlinedLinking(),
		},
	}
}

func flattenClientIdentityAssertionAuthorizationGrant(grant *management.IdentityAssertionAuthorizationGrant) []interface{} {
	if grant == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"active": grant.GetActive(),
		},
	}
}

func flattenClientGrant(data *schema.ResourceData, clientGrant *management.ClientGrant) error {
	result := multierror.Append(
		data.Set("client_id", clientGrant.GetClientID()),
		data.Set("audience", clientGrant.GetAudience()),
		data.Set("allow_any_organization", clientGrant.GetAllowAnyOrganization()),
		data.Set("organization_usage", clientGrant.GetOrganizationUsage()),
		data.Set("subject_type", clientGrant.GetSubjectType()),
		data.Set("authorization_details_types", clientGrant.GetAuthorizationDetailsTypes()),
		data.Set("is_system", clientGrant.GetIsSystem()),
		data.Set("allow_all_scopes", clientGrant.GetAllowAllScopes()),
		data.Set("default_for", clientGrant.GetDefaultFor()),
	)

	// Only persist scopes when allow_all_scopes is false. When true the Auth0
	// API returns scope:[] which, if written to state, causes terraform
	// plan -generate-config-out to emit scopes = [] alongside
	// allow_all_scopes = true — a combination the validator correctly rejects.
	if !clientGrant.GetAllowAllScopes() {
		result = multierror.Append(result, data.Set("scopes", clientGrant.GetScope()))
	}

	return result.ErrorOrNil()
}

func flattenClientForDataSource(ctx context.Context, api *management.Management, data *schema.ResourceData, client *management.Client) error {
	clientSecret := client.GetClientSecret()
	if data.Get("hide_client_secret").(bool) {
		clientSecret = ""
	}

	result := multierror.Append(
		flattenClient(data, client),
		data.Set("client_secret", clientSecret),
		data.Set("token_endpoint_auth_method", client.GetTokenEndpointAuthMethod()),
	)

	sro, err := flattenSignedRequestObject(ctx, api, data, false, client.GetSignedRequestObject())
	result = multierror.Append(result, err, data.Set("signed_request_object", sro))

	authMethods, err := flattenClientAuthenticationMethods(ctx, api, data, false, client.GetClientAuthenticationMethods())
	result = multierror.Append(result, err, data.Set("client_authentication_methods", authMethods))

	return result.ErrorOrNil()
}

func flattenClientCredentials(ctx context.Context, api *management.Management, data *schema.ResourceData, client *management.Client) error {
	signedRequestObject, err := flattenSignedRequestObject(ctx, api, data, true, client.GetSignedRequestObject())
	result := multierror.Append(
		err,
		data.Set("client_id", client.GetClientID()),
		data.Set("signed_request_object", signedRequestObject),
	)

	tokenVaultPrivilegedAccess, err := flattenTokenVaultPrivilegedAccess(
		ctx, api, data, client.GetTokenVaultPrivilegedAccess(),
	)
	result = multierror.Append(
		result,
		err,
		data.Set("token_vault_privileged_access", tokenVaultPrivilegedAccess),
	)

	if v, ok := data.GetOk("client_secret_wo_version"); ok {
		result = multierror.Append(result, data.Set("client_secret_wo_version", v))
	} else {
		result = multierror.Append(result, data.Set("client_secret", client.GetClientSecret()))
	}

	authenticationMethods, err := flattenClientAuthenticationMethods(ctx, api, data, true, client.GetClientAuthenticationMethods())
	result = multierror.Append(result, err)
	if len(authenticationMethods) > 0 {
		for key, method := range authenticationMethods[0] {
			if method != nil {
				result = multierror.Append(result, data.Set("authentication_method", key))
			}
			result = multierror.Append(result, data.Set(key, method))
		}
	} else {
		result = multierror.Append(
			result,
			data.Set("private_key_jwt", nil),
			data.Set("tls_client_auth", nil),
			data.Set("self_signed_tls_client_auth", nil),
		)

		if client.GetTokenEndpointAuthMethod() == "" {
			switch client.GetAppType() {
			case "native", "spa":
				result = multierror.Append(result, data.Set("authentication_method", "none"))
			case "regular_web", "non_interactive":
				result = multierror.Append(result, data.Set("authentication_method", "client_secret_post"))
			default:
				result = multierror.Append(result, data.Set("authentication_method", "client_secret_basic"))
			}
		} else {
			result = multierror.Append(result, data.Set("authentication_method", client.GetTokenEndpointAuthMethod()))
		}
	}

	return result.ErrorOrNil()
}

func flattenClientAuthenticationMethods(
	ctx context.Context,
	api *management.Management,
	data *schema.ResourceData,
	isResource bool,
	authMethods *management.ClientAuthenticationMethods,
) ([]map[string]interface{}, error) {
	if authMethods == nil {
		return nil, nil
	}

	resultMap := map[string]interface{}{
		"private_key_jwt":             nil,
		"tls_client_auth":             nil,
		"self_signed_tls_client_auth": nil,
	}

	// An authentication method block the resource does not declare was configured
	// elsewhere. Recording it would both claim its credentials and overwrite
	// authentication_method, so the next apply would switch the method back and
	// delete them. The data source reports every block either way.
	declared := func(attribute string) bool {
		return !isResource || credentialBlockDeclared(data, attribute)
	}

	if authMethods.GetPrivateKeyJWT() != nil && declared("private_key_jwt") {
		if credentials, err := flattenCredentials(
			ctx, api, data, isResource, "private_key_jwt",
			authMethods.GetPrivateKeyJWT().GetCredentials(),
		); err != nil {
			return nil, err
		} else if credentials != nil {
			resultMap["private_key_jwt"] = []interface{}{
				map[string]interface{}{
					"credentials": credentials,
				},
			}
		}
	}

	if authMethods.GetTLSClientAuth() != nil && declared("tls_client_auth") {
		if credentials, err := flattenCredentials(
			ctx, api, data, isResource, "tls_client_auth",
			authMethods.GetTLSClientAuth().GetCredentials(),
		); err != nil {
			return nil, err
		} else if credentials != nil {
			resultMap["tls_client_auth"] = []interface{}{
				map[string]interface{}{
					"credentials": credentials,
				},
			}
		}
	}

	if authMethods.GetSelfSignedTLSClientAuth() != nil && declared("self_signed_tls_client_auth") {
		if credentials, err := flattenCredentials(
			ctx, api, data, isResource, "self_signed_tls_client_auth",
			authMethods.GetSelfSignedTLSClientAuth().GetCredentials(),
		); err != nil {
			return nil, err
		} else if credentials != nil {
			resultMap["self_signed_tls_client_auth"] = []interface{}{
				map[string]interface{}{
					"credentials": credentials,
				},
			}
		}
	}

	// The auth0_client_credentials resource has no workload_federation attribute, so only the data source reports it.
	if !isResource {
		resultMap["workload_federation"] = flattenWorkloadFederation(authMethods.GetWorkloadFederation())
	}

	if len(resultMap) == 0 {
		return nil, nil
	}

	return []map[string]interface{}{resultMap}, nil
}

func flattenSignedRequestObject(
	ctx context.Context,
	api *management.Management,
	data *schema.ResourceData,
	isResource bool,
	sro *management.ClientSignedRequestObject,
) ([]interface{}, error) {
	if sro == nil {
		return nil, nil
	}

	// A JAR configuration the resource does not declare belongs to whoever set it
	// up. Leave it out of state so we never rotate or delete it. The data source
	// reports it either way.
	if isResource && !credentialBlockDeclared(data, "signed_request_object") {
		return nil, nil
	}

	if credentials, err := flattenCredentials(
		ctx, api, data, isResource, "signed_request_object",
		sro.GetCredentials(),
	); err != nil {
		return nil, err
	} else if credentials != nil {
		return []interface{}{
			map[string]interface{}{
				"required":    sro.GetRequired(),
				"credentials": credentials,
			},
		}, nil
	}
	return nil, nil
}

// flattenTokenVaultPrivilegedAccess maps the Token Vault privileged access object
// into state.
func flattenTokenVaultPrivilegedAccess(
	ctx context.Context,
	api *management.Management,
	data *schema.ResourceData,
	tokenVault *management.ClientTokenVaultPrivilegedAccess,
) ([]interface{}, error) {
	if tokenVault == nil {
		return nil, nil
	}

	// A privileged worker the resource does not declare belongs to whoever set it
	// up. Leave it out of state so we never rotate or delete its credentials.
	if !credentialBlockDeclared(data, "token_vault_privileged_access") {
		return nil, nil
	}

	credentials, err := flattenCredentials(
		ctx, api, data, true, "token_vault_privileged_access",
		tokenVault.GetCredentials(),
	)
	if err != nil {
		return nil, err
	}

	grants := make([]interface{}, 0, len(tokenVault.GetGrants()))
	for _, grant := range tokenVault.GetGrants() {
		grants = append(grants, map[string]interface{}{
			"connection": grant.GetConnection(),
			"scopes":     grant.GetScopes(),
		})
	}

	return []interface{}{
		map[string]interface{}{
			"credentials":  credentials,
			"ip_allowlist": tokenVault.GetIPAllowlist(),
			"grants":       grants,
		},
	}, nil
}

func flattenCredentials(
	ctx context.Context,
	api *management.Management,
	data *schema.ResourceData,
	isResource bool,
	attribute string,
	credentials []management.Credential,
) ([]interface{}, error) {
	if credentials == nil {
		return nil, nil
	}

	// A slot listing carries bare {id} references, so each record has to be
	// fetched before it can be attributed. Ownership is decided on the full set,
	// then state is built from what is left.
	fetched := make([]management.Credential, 0, len(credentials))
	for _, cred := range credentials {
		credential, err := api.Client.GetCredential(ctx, data.Id(), cred.GetID())
		if err != nil {
			return nil, err
		}
		fetched = append(fetched, *credential)
	}

	if isResource {
		var skippedIDs []string
		fetched, skippedIDs = filterOwnedCredentials(data, attribute, fetched)

		if len(skippedIDs) > 0 {
			tflog.Warn(ctx, "Client credential left unmanaged", map[string]interface{}{
				"client_id":      data.Id(),
				"attribute":      attribute,
				"credential_ids": skippedIDs,
			})
		}
	}

	stateCredentials := make([]interface{}, 0)
	for index := range fetched {
		credential := &fetched[index]

		stateCredential := map[string]interface{}{
			"id":              credential.GetID(),
			"name":            credential.GetName(),
			"credential_type": credential.GetCredentialType(),
			"created_at":      credential.GetCreatedAt().Format(timeRFC3339WithMilliseconds),
			"updated_at":      credential.GetUpdatedAt().Format(timeRFC3339WithMilliseconds),
		}
		if credential.ExpiresAt != nil {
			stateCredential["expires_at"] = credential.GetExpiresAt().Format(timeRFC3339WithMilliseconds)
		}
		switch credential.GetCredentialType() {
		case "public_key":
			stateCredential["algorithm"] = credential.GetAlgorithm()
			stateCredential["key_id"] = credential.GetKeyID()

			// Both of these attributes hold credentials in a TypeSet, whose element
			// indexes are hashes rather than positions, so the credential has to be
			// found by identity instead of by index.
			if isResource && (attribute == "private_key_jwt" || attribute == "token_vault_privileged_access") {
				statePEM, parseExpiry := findCredentialInState(data, attribute, credential.GetID())
				if statePEM == "" {
					statePEM, parseExpiry = findCredentialInStateByName(data, attribute, credential.GetName())
				}
				// Detect external key rotation: if the PEM in state no longer
				// matches the API-returned key_id, clear it so Terraform sees drift.
				if statePEM != "" && credential.GetKeyID() != "" {
					if jwkThumbprint(statePEM) != credential.GetKeyID() {
						statePEM = ""
					}
				}
				stateCredential["pem"] = statePEM
				stateCredential["parse_expiry_from_cert"] = parseExpiry
			} else if isResource {
				stateCredential["pem"] = data.Get(
					fmt.Sprintf("%s.0.credentials.%d.pem", attribute, index),
				)
				stateCredential["parse_expiry_from_cert"] = data.Get(
					fmt.Sprintf("%s.0.credentials.%d.parse_expiry_from_cert", attribute, index),
				)
			}
		case "cert_subject_dn":
			stateCredential["subject_dn"] = credential.GetSubjectDN()

			if isResource {
				stateCredential["pem"] = data.Get(
					fmt.Sprintf("%s.0.credentials.%d.pem", attribute, index),
				)
			}
		case "x509_cert":
			if isResource {
				stateCredential["pem"] = data.Get(
					fmt.Sprintf("%s.0.credentials.%d.pem", attribute, index),
				)
			}
		}

		stateCredentials = append(stateCredentials, stateCredential)
	}

	return stateCredentials, nil
}

// findCredentialInState looks up a credential's PEM and parse_expiry_from_cert
// from the current state by matching on credential ID. This avoids positional
// index issues when credentials is a TypeSet.
func findCredentialInState(data *schema.ResourceData, attribute string, credentialID string) (string, bool) {
	credentialsRaw := data.Get(fmt.Sprintf("%s.0.credentials", attribute))
	if credentialsRaw == nil {
		return "", false
	}

	credSet, ok := credentialsRaw.(*schema.Set)
	if !ok {
		return "", false
	}

	for _, item := range credSet.List() {
		credMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if id, _ := credMap["id"].(string); id == credentialID {
			pem, _ := credMap["pem"].(string)
			parseExpiry, _ := credMap["parse_expiry_from_cert"].(bool)
			return pem, parseExpiry
		}
	}

	return "", false
}

// findCredentialInStateByName searches all credentials in the planned state by
// name. Used as a fallback for newly created credentials whose IDs aren't in
// state yet but whose name matches the API response.
func findCredentialInStateByName(data *schema.ResourceData, attribute string, name string) (string, bool) {
	credentialsRaw := data.Get(fmt.Sprintf("%s.0.credentials", attribute))
	if credentialsRaw == nil {
		return "", false
	}

	credSet, ok := credentialsRaw.(*schema.Set)
	if !ok {
		return "", false
	}

	for _, item := range credSet.List() {
		credMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		n, _ := credMap["name"].(string)
		if n == name {
			pem, _ := credMap["pem"].(string)
			parseExpiry, _ := credMap["parse_expiry_from_cert"].(bool)
			return pem, parseExpiry
		}
	}

	return "", false
}

func flattenClientList(data *schema.ResourceData, clients []*management.Client, hideClientSecret bool) error {
	if clients == nil {
		return data.Set("clients", make([]map[string]interface{}, 0))
	}

	clientList := make([]map[string]interface{}, 0, len(clients))
	for _, client := range clients {
		clientSecret := client.GetClientSecret()
		if hideClientSecret {
			clientSecret = ""
		}

		clientMap := map[string]interface{}{
			"client_id":                           client.GetClientID(),
			"client_secret":                       clientSecret,
			"name":                                client.GetName(),
			"description":                         client.GetDescription(),
			"app_type":                            client.GetAppType(),
			"is_first_party":                      client.GetIsFirstParty(),
			"is_token_endpoint_ip_header_trusted": client.GetIsTokenEndpointIPHeaderTrusted(),
			"callbacks":                           client.GetCallbacks(),
			"allowed_logout_urls":                 client.GetAllowedLogoutURLs(),
			"allowed_origins":                     client.GetAllowedOrigins(),
			"allowed_clients":                     client.GetAllowedClients(),
			"grant_types":                         client.GetGrantTypes(),
			"web_origins":                         client.GetWebOrigins(),
			"client_metadata":                     client.GetClientMetadata(),
			"external_client_id":                  client.GetExternalClientID(),
			"external_metadata_type":              client.GetExternalMetadataType(),
			"external_metadata_created_by":        client.GetExternalMetadataCreatedBy(),
			"external_metadata_status":            client.GetExternalMetadataStatus(),
			"jwks_uri":                            client.GetJwksURI(),
			"oidc_support":                        flattenClientOIDCSupport(client.GetOIDCSupport()),
		}
		clientList = append(clientList, clientMap)
	}

	return data.Set("clients", clientList)
}

func flattenExpressConfiguration(ec *management.ExpressConfiguration) []interface{} {
	if ec == nil {
		return nil
	}

	result := map[string]interface{}{
		"initiate_login_uri_template": ec.GetInitiateLoginURITemplate(),
		"user_attribute_profile_id":   ec.GetUserAttributeProfileID(),
		"connection_profile_id":       ec.GetConnectionProfileID(),
		"enable_client":               ec.GetEnableClient(),
		"enable_organization":         ec.GetEnableOrganization(),
		"okta_oin_client_id":          ec.GetOktaOINClientID(),
		"admin_login_domain":          ec.GetAdminLoginDomain(),
		"okta_oin_listing_url":        ec.GetOktaOINListingURL(),
		"oin_submission_id":           ec.GetOINSubmissionID(),
	}

	// Flatten linked_clients.
	if linkedClients := ec.GetLinkedClients(); len(linkedClients) > 0 {
		linkedClientsList := make([]interface{}, len(linkedClients))
		for i, lc := range linkedClients {
			linkedClientsList[i] = map[string]interface{}{
				"client_id": lc.GetClientID(),
			}
		}
		result["linked_clients"] = linkedClientsList
	}

	return []interface{}{result}
}

func flattenMyOrganizationConfiguration(moc *management.MyOrganizationConfiguration) []interface{} {
	if moc == nil {
		return nil
	}

	result := map[string]interface{}{
		"connection_profile_id":               moc.GetConnectionProfileID(),
		"user_attribute_profile_id":           moc.GetUserAttributeProfileID(),
		"connection_deletion_behavior":        moc.GetConnectionDeletionBehavior(),
		"invitation_landing_client_id":        moc.GetInvitationLandingClientID(),
		"enforce_permission_ceiling":          moc.GetEnforcePermissionCeiling(),
		"enforce_self_assignment_restriction": moc.GetEnforceSelfAssignmentRestriction(),
	}

	if strategies := moc.GetAllowedStrategies(); len(strategies) > 0 {
		result["allowed_strategies"] = strategies
	}

	if tpca := flattenMyOrganizationConfigurationThirdPartyClientAccess(moc.GetThirdPartyClientAccess()); tpca != nil {
		result["third_party_client_access"] = tpca
	}

	return []interface{}{result}
}

func flattenMyOrganizationConfigurationThirdPartyClientAccess(tpca *management.MyOrganizationThirdPartyClientAccess) []interface{} {
	if tpca == nil {
		return nil
	}

	result := map[string]interface{}{
		"default_value": tpca.GetDefaultValue(),
	}

	if tpca.AllowedValues != nil {
		result["allowed_values"] = *tpca.AllowedValues
	}

	return []interface{}{result}
}
