package connection

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/auth0/go-auth0"
	"github.com/auth0/go-auth0/management"
	managementv3 "github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/value"
)

var expandConnectionOptionsMap = map[string]expandConnectionOptionsFunc{
	// Database Connection.
	management.ConnectionStrategyAuth0: expandConnectionOptionsAuth0,

	// Social Connections.
	management.ConnectionStrategyGoogleOAuth2:        expandConnectionOptionsGoogleOAuth2,
	management.ConnectionStrategyOAuth2:              expandConnectionOptionsOAuth2,
	management.ConnectionStrategyDropbox:             expandConnectionOptionsOAuth2,
	management.ConnectionStrategyBitBucket:           expandConnectionOptionsOAuth2,
	management.ConnectionStrategyPaypal:              expandConnectionOptionsOAuth2,
	management.ConnectionStrategyTwitter:             expandConnectionOptionsOAuth2,
	management.ConnectionStrategyAmazon:              expandConnectionOptionsOAuth2,
	management.ConnectionStrategyYahoo:               expandConnectionOptionsOAuth2,
	management.ConnectionStrategyBox:                 expandConnectionOptionsOAuth2,
	management.ConnectionStrategyWordpress:           expandConnectionOptionsOAuth2,
	management.ConnectionStrategyShopify:             expandConnectionOptionsOAuth2,
	management.ConnectionStrategyLine:                expandConnectionOptionsOAuth2,
	management.ConnectionStrategyCustom:              expandConnectionOptionsOAuth2,
	management.ConnectionStrategyFacebook:            expandConnectionOptionsFacebook,
	management.ConnectionStrategyApple:               expandConnectionOptionsApple,
	management.ConnectionStrategyLinkedin:            expandConnectionOptionsLinkedin,
	management.ConnectionStrategyGitHub:              expandConnectionOptionsGitHub,
	management.ConnectionStrategyWindowsLive:         expandConnectionOptionsWindowsLive,
	management.ConnectionStrategySalesforce:          expandConnectionOptionsSalesforce,
	management.ConnectionStrategySalesforceCommunity: expandConnectionOptionsSalesforce,
	management.ConnectionStrategySalesforceSandbox:   expandConnectionOptionsSalesforce,

	// Passwordless Connections.
	management.ConnectionStrategySMS:   expandConnectionOptionsSMS,
	management.ConnectionStrategyEmail: expandConnectionOptionsEmail,

	// Enterprise Connections.
	management.ConnectionStrategyOIDC:         expandConnectionOptionsOIDC,
	management.ConnectionStrategyGoogleApps:   expandConnectionOptionsGoogleApps,
	management.ConnectionStrategyOkta:         expandConnectionOptionsOkta,
	management.ConnectionStrategyAD:           expandConnectionOptionsAD,
	management.ConnectionStrategyAzureAD:      expandConnectionOptionsAzureAD,
	management.ConnectionStrategySAML:         expandConnectionOptionsSAML,
	management.ConnectionStrategyADFS:         expandConnectionOptionsADFS,
	management.ConnectionStrategyPingFederate: expandConnectionOptionsPingFederate,

	management.ConnectionStrategyOAuth1: expandConnectionOptionsOAuth1,
}

type expandConnectionOptionsFunc func(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics)

type scoper interface {
	Scopes() []string
	SetScopes(enable bool, scopes ...string)
}

func expandConnection(
	ctx context.Context,
	data *schema.ResourceData,
	api *management.Management,
) (*management.Connection, diag.Diagnostics) {
	config := data.GetRawConfig()

	connection := &management.Connection{
		DisplayName:                 value.String(config.GetAttr("display_name")),
		IsDomainConnection:          value.Bool(config.GetAttr("is_domain_connection")),
		Metadata:                    value.MapOfStrings(config.GetAttr("metadata")),
		Authentication:              expandConnectionAuthentication(data),
		ConnectedAccounts:           expandConnectionConnectedAccounts(data),
		CrossAppAccessRequestingApp: expandConnectionCrossAppAccessRequestingApp(data),
		CrossAppAccessResourceApp:   expandConnectionCrossAppAccessResourceApp(data),
	}

	strategy := data.Get("strategy").(string)

	if data.IsNewResource() {
		connection.Name = value.String(config.GetAttr("name"))
		connection.Strategy = &strategy
	}

	if data.HasChange("realms") {
		connection.Realms = value.Strings(config.GetAttr("realms"))
	}

	var diagnostics diag.Diagnostics
	connection.Options, diagnostics = expandConnectionOptions(data, strategy)

	if connectionIsEnterprise(strategy) {
		connection.ShowAsButton = value.Bool(config.GetAttr("show_as_button"))

		if !data.IsNewResource() && connection.Options != nil {
			err := passThroughUnconfigurableConnectionOptions(ctx, api, data.Id(), strategy, connection)
			if err != nil {
				return nil, diag.FromErr(err)
			}
		}
	}

	// Updating a database connection needs the stored options: the PATCH payload
	// replaces options wholesale, so values the configuration cannot supply have to
	// be read back and carried over. The strategy check also guards the type
	// assertions below — only the auth0 strategy uses *management.ConnectionOptions.
	if !data.IsNewResource() && strategy == management.ConnectionStrategyAuth0 && connection.Options != nil {
		apiConn, err := api.Connection.Read(ctx, data.Id())
		if err != nil {
			return nil, diag.FromErr(err)
		}

		options := connection.Options.(*management.ConnectionOptions)
		apiOptions := apiConn.Options.(*management.ConnectionOptions)

		// Prevent erasing database configuration secrets.
		diagnostics = append(
			diagnostics,
			checkForUnmanagedConfigurationSecrets(
				options.GetConfiguration(),
				apiOptions.GetConfiguration(),
			)...,
		)

		// The API reads a missing unique as true and rejects the PATCH when the
		// stored value is false, so the stored value has to be sent back.
		echoEmailAttributeUnique(options, apiOptions)
	}

	return connection, diagnostics
}

func expandConnectionAuthentication(data *schema.ResourceData) *management.Authentication {
	if !data.HasChange("authentication") {
		return nil
	}

	rawConfig := data.GetRawConfig().GetAttr("authentication")
	if rawConfig.IsNull() || rawConfig.LengthInt() == 0 {
		return nil
	}

	var authentication management.Authentication

	rawConfig.ForEachElement(func(_, config cty.Value) (stop bool) {
		authentication.Active = value.Bool(config.GetAttr("active"))
		return stop
	})

	return &authentication
}

func expandConnectionConnectedAccounts(data *schema.ResourceData) *management.ConnectedAccounts {
	if !data.HasChange("connected_accounts") {
		return nil
	}

	rawConfig := data.GetRawConfig().GetAttr("connected_accounts")
	if rawConfig.IsNull() || rawConfig.LengthInt() == 0 {
		return nil
	}

	var connectedAccounts management.ConnectedAccounts

	rawConfig.ForEachElement(func(_, config cty.Value) (stop bool) {
		connectedAccounts.Active = value.Bool(config.GetAttr("active"))

		return stop
	})

	return &connectedAccounts
}

func expandConnectionCrossAppAccessRequestingApp(data *schema.ResourceData) *management.CrossAppAccessRequestingApp {
	if !data.HasChange("cross_app_access_requesting_app") {
		return nil
	}

	rawConfig := data.GetRawConfig().GetAttr("cross_app_access_requesting_app")
	if rawConfig.IsNull() || rawConfig.LengthInt() == 0 {
		return nil
	}

	var crossAppAccessRequestingApp management.CrossAppAccessRequestingApp

	rawConfig.ForEachElement(func(_, config cty.Value) (stop bool) {
		crossAppAccessRequestingApp.Active = value.Bool(config.GetAttr("active"))

		return stop
	})

	return &crossAppAccessRequestingApp
}

func expandConnectionCrossAppAccessResourceApp(data *schema.ResourceData) *management.CrossAppAccessResourceApp {
	if !data.HasChange("cross_app_access_resource_app") {
		return nil
	}

	var resourceApp *management.CrossAppAccessResourceApp

	// Returns nil when removed; updateConnection sends the null PATCH to actually remove it.
	data.GetRawConfig().GetAttr("cross_app_access_resource_app").ForEachElement(func(_, config cty.Value) (stop bool) {
		resourceApp = &management.CrossAppAccessResourceApp{
			Status: value.String(config.GetAttr("status")),
		}

		return stop
	})

	return resourceApp
}

// isConnectionCrossAppAccessResourceAppNull reports whether the block was removed from config.
func isConnectionCrossAppAccessResourceAppNull(data *schema.ResourceData) bool {
	if !data.HasChange("cross_app_access_resource_app") {
		return false
	}

	rawConfig := data.GetRawConfig().GetAttr("cross_app_access_resource_app")
	return rawConfig.IsNull() || rawConfig.LengthInt() == 0
}

func connectionIsEnterprise(strategy string) bool {
	switch strategy {
	case management.ConnectionStrategyGoogleApps,
		management.ConnectionStrategyOIDC,
		management.ConnectionStrategyOkta,
		management.ConnectionStrategyAD,
		management.ConnectionStrategyAzureAD,
		management.ConnectionStrategySAML,
		management.ConnectionStrategyADFS,
		management.ConnectionStrategyPingFederate:
		return true
	default:
		return false
	}
}

func expandConnectionOptions(data *schema.ResourceData, strategy string) (interface{}, diag.Diagnostics) {
	var diagnostics diag.Diagnostics
	var connectionOptions interface{}

	data.GetRawConfig().GetAttr("options").ForEachElement(func(_ cty.Value, optionsConfig cty.Value) (stop bool) {
		connectionOptionsFunc, ok := expandConnectionOptionsMap[strategy]
		if !ok {
			diagnostics = append(diagnostics, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Unsupported Connection Strategy",
				Detail: fmt.Sprintf(
					"Raise an issue at %s in order to have the following connection strategy supported: %q",
					"https://github.com/auth0/terraform-provider-auth0/issues/new",
					strategy,
				),
				AttributePath: cty.Path{cty.GetAttrStep{Name: "strategy"}},
			})

			return true
		}

		connectionOptions, diagnostics = connectionOptionsFunc(data, optionsConfig)

		return true
	})

	return connectionOptions, diagnostics
}

// clientSecretForOptions returns the write-only client secret value when set;
// otherwise, it falls back to the legacy nested options.client_secret.
// It is read from the full raw config. The secret is resent on every
// apply (not only when the version changes), because the connection PATCH
// replaces options wholesale; omitting it would wipe the stored secret.
func clientSecretForOptions(data *schema.ResourceData, config cty.Value) *string {
	if writeOnly := data.GetRawConfig().GetAttr("options_client_secret_wo"); !writeOnly.IsNull() {
		return value.String(writeOnly)
	}

	return value.String(config.GetAttr("client_secret"))
}

func expandConnectionOptionsGitHub(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsGitHub{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsAuthenticationMethods(config cty.Value) *management.AuthenticationMethods {
	var authMethods *management.AuthenticationMethods
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			authMethods = &management.AuthenticationMethods{}

			authMethods.Password = expandConnectionOptionsAuthenticationMethodsPassword(attributes.GetAttr("password"))
			authMethods.Passkey = expandConnectionOptionsAuthenticationMethodsPasskey(attributes.GetAttr("passkey"))
			authMethods.EmailOTP = expandConnectionOptionsAuthenticationMethodsEmailOTP(attributes.GetAttr("email_otp"))
			authMethods.PhoneOTP = expandConnectionOptionsAuthenticationMethodsPhoneOTP(attributes.GetAttr("phone_otp"))

			return stop
		})
	return authMethods
}

func expandConnectionOptionsAuthenticationMethodsPassword(config cty.Value) *management.PasswordAuthenticationMethod {
	var passwordAuth *management.PasswordAuthenticationMethod
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			passwordAuth = &management.PasswordAuthenticationMethod{
				Enabled:        value.Bool(attributes.GetAttr("enabled")),
				APIBehavior:    value.String(attributes.GetAttr("api_behavior")),
				SignupBehavior: value.String(attributes.GetAttr("signup_behavior")),
			}
			return stop
		})
	return passwordAuth
}

func expandConnectionOptionsAuthenticationMethodsPasskey(config cty.Value) *management.PasskeyAuthenticationMethod {
	var passkeyAuth *management.PasskeyAuthenticationMethod
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			passkeyAuth = &management.PasskeyAuthenticationMethod{
				Enabled:        value.Bool(attributes.GetAttr("enabled")),
				SignupBehavior: value.String(attributes.GetAttr("signup_behavior")),
			}
			return stop
		})
	return passkeyAuth
}

func expandConnectionOptionsAuthenticationMethodsEmailOTP(config cty.Value) *management.EmailOTPAuthenticationMethod {
	var emailOTPAuth *management.EmailOTPAuthenticationMethod
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			emailOTPAuth = &management.EmailOTPAuthenticationMethod{
				Enabled: value.Bool(attributes.GetAttr("enabled")),
			}
			return stop
		})
	return emailOTPAuth
}

func expandConnectionOptionsAuthenticationMethodsPhoneOTP(config cty.Value) *management.PhoneOTPAuthenticationMethod {
	var phoneOTPAuth *management.PhoneOTPAuthenticationMethod
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			phoneOTPAuth = &management.PhoneOTPAuthenticationMethod{
				Enabled: value.Bool(attributes.GetAttr("enabled")),
			}
			return stop
		})
	return phoneOTPAuth
}

func expandConnectionOptionsPasskeyOptions(config cty.Value) *management.PasskeyOptions {
	var passkeyOptions *management.PasskeyOptions
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			passkeyOptions = &management.PasskeyOptions{}

			if attributes.Type().HasAttribute("challenge_ui") {
				passkeyOptions.ChallengeUI = value.String(attributes.GetAttr("challenge_ui"))
			}
			if attributes.Type().HasAttribute("local_enrollment_enabled") {
				passkeyOptions.LocalEnrollmentEnabled = value.Bool(attributes.GetAttr("local_enrollment_enabled"))
			}
			if attributes.Type().HasAttribute("progressive_enrollment_enabled") {
				passkeyOptions.ProgressiveEnrollmentEnabled = value.Bool(attributes.GetAttr("progressive_enrollment_enabled"))
			}

			return stop
		})
	return passkeyOptions
}

func expandConnectionOptionsCustomPasswordHash(config cty.Value) *management.CustomPasswordHash {
	var customPasswordHash *management.CustomPasswordHash
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			customPasswordHash = &management.CustomPasswordHash{
				ActionID: value.String(attributes.GetAttr("action_id")),
			}
			return stop
		})
	return customPasswordHash
}

func expandConnectionOptionsAttributes(config cty.Value) *management.ConnectionOptionsAttributes {
	var coa *management.ConnectionOptionsAttributes
	config.ForEachElement(
		func(_ cty.Value, attributes cty.Value) (stop bool) {
			coa = &management.ConnectionOptionsAttributes{
				Email:       expandConnectionOptionsEmailAttribute(attributes),
				Username:    expandConnectionOptionsUsernameAttribute(attributes),
				PhoneNumber: expandConnectionOptionsPhoneNumberAttribute(attributes),
			}
			return stop
		})
	return coa
}

func expandConnectionOptionsOTPSettings(otpConfig cty.Value) *management.ConnectionOptionsOTPSettings {
	var otpSettings *management.ConnectionOptionsOTPSettings
	otpConfig.ForEachElement(
		func(_ cty.Value, settings cty.Value) (stop bool) {
			otpSettings = &management.ConnectionOptionsOTPSettings{
				Email: expandConnectionOptionsOTPChannelSettings(settings.GetAttr("email")),
				Phone: expandConnectionOptionsOTPChannelSettings(settings.GetAttr("phone")),
			}
			return stop
		})
	return otpSettings
}

func expandConnectionOptionsOTPChannelSettings(otpChannelConfig cty.Value) *management.ConnectionOptionsOTPChannelSettings {
	var channel *management.ConnectionOptionsOTPChannelSettings
	otpChannelConfig.ForEachElement(
		func(_ cty.Value, settings cty.Value) (stop bool) {
			channel = &management.ConnectionOptionsOTPChannelSettings{
				OTPLength: value.Int(settings.GetAttr("otp_length")),
				OTPExpiry: value.Int(settings.GetAttr("otp_expiry")),
			}
			return stop
		})
	return channel
}

func expandConnectionOptionsEmailAttribute(config cty.Value) *management.ConnectionOptionsEmailAttribute {
	var coea *management.ConnectionOptionsEmailAttribute
	config.GetAttr("email").ForEachElement(
		func(_ cty.Value, email cty.Value) (stop bool) {
			coea = &management.ConnectionOptionsEmailAttribute{
				Identifier:         expandConnectionOptionsAttributeIdentifier(email),
				ProfileRequired:    value.Bool(email.GetAttr("profile_required")),
				VerificationMethod: (*management.ConnectionOptionsEmailAttributeVerificationMethod)(value.String(email.GetAttr("verification_method"))),
				Signup:             expandConnectionOptionsAttributeSignup(email),
				// The API rejects a PATCH that omits unique when the stored value is
				// false, so it is always sent. On updates echoEmailAttributeUnique
				// overwrites this with the stored value, since the property is
				// immutable; the configured value only takes effect on a create or
				// when the email attribute is being added.
				Unique: value.Bool(email.GetAttr("unique")),
			}
			return stop
		})
	return coea
}

// echoEmailAttributeUnique overwrites the unique value in an update payload with
// the value the API has stored.
//
// The Management API treats a missing options.attributes.email.unique as an
// implicit true, so omitting it on a connection where it is false reads as an
// attempt to flip the value and fails with "cannot patch unique property on email
// attribute"; even when the update leaves the email attribute untouched. The
// property is immutable, so echoing the stored value is always what the API
// expects: a configuration that agrees is unchanged by this, and one that
// disagrees is already rejected at plan time by validateConnection.
func echoEmailAttributeUnique(options, apiOptions *management.ConnectionOptions) {
	emailAttribute := options.GetAttributes().GetEmail()
	apiEmailAttribute := apiOptions.GetAttributes().GetEmail()

	// When the email attribute is being added there is no stored value to echo, so
	// the configured value is left in place for the API to accept or reject.
	if emailAttribute == nil || apiEmailAttribute == nil {
		return
	}

	emailAttribute.Unique = auth0.Bool(emailAttributeUnique(apiEmailAttribute))
}

func expandConnectionOptionsUsernameAttribute(config cty.Value) *management.ConnectionOptionsUsernameAttribute {
	var coua *management.ConnectionOptionsUsernameAttribute
	config.GetAttr("username").ForEachElement(
		func(_ cty.Value, username cty.Value) (stop bool) {
			coua = &management.ConnectionOptionsUsernameAttribute{
				Identifier:      expandConnectionOptionsAttributeIdentifier(username),
				ProfileRequired: value.Bool(username.GetAttr("profile_required")),
				Signup:          expandConnectionOptionsAttributeUsernameSignup(username),
				Validation:      expandConnectionOptionsAttributeValidation(username),
			}
			return stop
		})
	return coua
}

func expandConnectionOptionsPhoneNumberAttribute(config cty.Value) *management.ConnectionOptionsPhoneNumberAttribute {
	var copa *management.ConnectionOptionsPhoneNumberAttribute
	config.GetAttr("phone_number").ForEachElement(
		func(_ cty.Value, phoneNumber cty.Value) (stop bool) {
			copa = &management.ConnectionOptionsPhoneNumberAttribute{
				Identifier:      expandConnectionOptionsAttributeIdentifier(phoneNumber),
				ProfileRequired: value.Bool(phoneNumber.GetAttr("profile_required")),
				Signup:          expandConnectionOptionsAttributeSignup(phoneNumber),
			}
			return stop
		})
	return copa
}

func expandConnectionOptionsAttributeIdentifier(config cty.Value) *management.ConnectionOptionsAttributeIdentifier {
	var coai *management.ConnectionOptionsAttributeIdentifier
	config.GetAttr("identifier").ForEachElement(
		func(_ cty.Value, identifier cty.Value) (stop bool) {
			coai = &management.ConnectionOptionsAttributeIdentifier{
				Active:        value.Bool(identifier.GetAttr("active")),
				DefaultMethod: value.String(identifier.GetAttr("default_method")),
			}
			return stop
		})
	return coai
}

func expandConnectionOptionsAttributeUsernameSignup(config cty.Value) *management.ConnectionOptionsAttributeSignup {
	var coas *management.ConnectionOptionsAttributeSignup
	config.GetAttr("signup").ForEachElement(
		func(_ cty.Value, signup cty.Value) (stop bool) {
			coas = &management.ConnectionOptionsAttributeSignup{
				Status: value.String(signup.GetAttr("status")),
			}
			return stop
		})
	return coas
}

func expandConnectionOptionsAttributeSignup(config cty.Value) *management.ConnectionOptionsAttributeSignup {
	var coas *management.ConnectionOptionsAttributeSignup
	config.GetAttr("signup").ForEachElement(
		func(_ cty.Value, signup cty.Value) (stop bool) {
			coas = &management.ConnectionOptionsAttributeSignup{
				Status:       value.String(signup.GetAttr("status")),
				Verification: expandConnectionOptionsAttributeVerification(signup),
			}
			return stop
		})
	return coas
}

func expandConnectionOptionsAttributeVerification(config cty.Value) *management.ConnectionOptionsAttributeVerification {
	var coav *management.ConnectionOptionsAttributeVerification
	config.GetAttr("verification").ForEachElement(
		func(_ cty.Value, verification cty.Value) (stop bool) {
			coav = &management.ConnectionOptionsAttributeVerification{
				Active: value.Bool(verification.GetAttr("active")),
			}
			return stop
		})
	return coav
}

func expandConnectionOptionsAttributeValidation(config cty.Value) *management.ConnectionOptionsAttributeValidation {
	var coav *management.ConnectionOptionsAttributeValidation
	config.GetAttr("validation").ForEachElement(
		func(_ cty.Value, validation cty.Value) (stop bool) {
			coav = &management.ConnectionOptionsAttributeValidation{
				MinLength:    value.Int(validation.GetAttr("min_length")),
				MaxLength:    value.Int(validation.GetAttr("max_length")),
				AllowedTypes: expandConnectionOptionsAttributeAllowedTypes(validation),
			}
			return stop
		})
	return coav
}

func expandConnectionOptionsAttributeAllowedTypes(config cty.Value) *management.ConnectionOptionsAttributeAllowedTypes {
	var coaat *management.ConnectionOptionsAttributeAllowedTypes
	config.GetAttr("allowed_types").ForEachElement(
		func(_ cty.Value, allowedTypes cty.Value) (stop bool) {
			coaat = &management.ConnectionOptionsAttributeAllowedTypes{
				Email:       value.Bool(allowedTypes.GetAttr("email")),
				PhoneNumber: value.Bool(allowedTypes.GetAttr("phone_number")),
			}
			return stop
		})
	return coaat
}

func expandConnectionOptionsAuth0(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptions{
		PasswordPolicy:                   value.String(config.GetAttr("password_policy")),
		NonPersistentAttrs:               value.Strings(config.GetAttr("non_persistent_attrs")),
		SetUserAttributes:                value.String(config.GetAttr("set_user_root_attributes")),
		EnableScriptContext:              value.Bool(config.GetAttr("enable_script_context")),
		EnabledDatabaseCustomization:     value.Bool(config.GetAttr("enabled_database_customization")),
		BruteForceProtection:             value.Bool(config.GetAttr("brute_force_protection")),
		ImportMode:                       value.Bool(config.GetAttr("import_mode")),
		DisableSignup:                    value.Bool(config.GetAttr("disable_signup")),
		DisableSelfServiceChangePassword: value.Bool(config.GetAttr("disable_self_service_change_password")),
		RequiresUsername:                 value.Bool(config.GetAttr("requires_username")),
		CustomScripts:                    value.MapOfStrings(config.GetAttr("custom_scripts")),
		Configuration:                    value.MapOfStrings(config.GetAttr("configuration")),
		Attributes:                       expandConnectionOptionsAttributes(config.GetAttr("attributes")),
		StrategyVersion:                  value.Int(config.GetAttr("strategy_version")),
		RealmFallback:                    value.Bool(config.GetAttr("realm_fallback")),
		OTPSettings:                      expandConnectionOptionsOTPSettings(config.GetAttr("otp_settings")),
	}

	if precedence := value.Strings(config.GetAttr("precedence")); precedence != nil && len(*precedence) > 0 {
		options.Precedence = precedence
	}

	config.GetAttr("validation").ForEachElement(
		func(_ cty.Value, validation cty.Value) (stop bool) {
			validationOption := make(map[string]interface{})

			validation.GetAttr("username").ForEachElement(
				func(_ cty.Value, username cty.Value) (stop bool) {
					usernameValidation := make(map[string]*int)

					if usernameMinLength := value.Int(username.GetAttr("min")); usernameMinLength != nil {
						usernameValidation["min"] = usernameMinLength
					}
					if usernameMaxLength := value.Int(username.GetAttr("max")); usernameMaxLength != nil {
						usernameValidation["max"] = usernameMaxLength
					}

					if len(usernameValidation) > 0 {
						validationOption["username"] = usernameValidation
					}

					return stop
				},
			)

			if len(validationOption) > 0 {
				options.Validation = validationOption
			}

			return stop
		},
	)

	config.GetAttr("password_history").ForEachElement(
		func(_ cty.Value, passwordHistory cty.Value) (stop bool) {
			passwordHistoryOption := make(map[string]interface{})

			if enable := value.Bool(passwordHistory.GetAttr("enable")); enable != nil {
				passwordHistoryOption["enable"] = enable
			}

			if size := value.Int(passwordHistory.GetAttr("size")); size != nil && *size != 0 {
				passwordHistoryOption["size"] = size
			}

			if len(passwordHistoryOption) > 0 {
				options.PasswordHistory = passwordHistoryOption
			}

			return stop
		},
	)

	config.GetAttr("password_no_personal_info").ForEachElement(
		func(_ cty.Value, passwordNoPersonalInfo cty.Value) (stop bool) {
			if enable := value.Bool(passwordNoPersonalInfo.GetAttr("enable")); enable != nil {
				options.PasswordNoPersonalInfo = map[string]interface{}{
					"enable": enable,
				}
			}

			return stop
		},
	)

	config.GetAttr("password_dictionary").ForEachElement(
		func(_ cty.Value, passwordDictionary cty.Value) (stop bool) {
			passwordDictionaryOption := make(map[string]interface{})

			if enable := value.Bool(passwordDictionary.GetAttr("enable")); enable != nil {
				passwordDictionaryOption["enable"] = enable
			}
			if dictionary := value.Strings(passwordDictionary.GetAttr("dictionary")); dictionary != nil {
				passwordDictionaryOption["dictionary"] = dictionary
			}

			if len(passwordDictionaryOption) > 0 {
				options.PasswordDictionary = passwordDictionaryOption
			}

			return stop
		},
	)

	config.GetAttr("password_complexity_options").ForEachElement(
		func(_ cty.Value, passwordComplexity cty.Value) (stop bool) {
			if minLength := value.Int(passwordComplexity.GetAttr("min_length")); minLength != nil {
				options.PasswordComplexityOptions = map[string]interface{}{
					"min_length": minLength,
				}
			}

			return stop
		},
	)

	config.GetAttr("mfa").ForEachElement(
		func(_ cty.Value, mfa cty.Value) (stop bool) {
			mfaOption := make(map[string]interface{})

			if active := value.Bool(mfa.GetAttr("active")); active != nil {
				mfaOption["active"] = active
			}
			if returnEnrollSettings := value.Bool(mfa.GetAttr("return_enroll_settings")); returnEnrollSettings != nil {
				mfaOption["return_enroll_settings"] = returnEnrollSettings
			}

			if len(mfaOption) > 0 {
				options.MFA = mfaOption
			}

			return stop
		},
	)

	if config.Type().HasAttribute("authentication_methods") && !config.GetAttr("authentication_methods").IsNull() {
		options.AuthenticationMethods = expandConnectionOptionsAuthenticationMethods(config.GetAttr("authentication_methods"))
	}

	if config.Type().HasAttribute("passkey_options") && !config.GetAttr("passkey_options").IsNull() {
		options.PasskeyOptions = expandConnectionOptionsPasskeyOptions(config.GetAttr("passkey_options"))
	}

	if config.Type().HasAttribute("custom_password_hash") && !config.GetAttr("custom_password_hash").IsNull() {
		options.CustomPasswordHash = expandConnectionOptionsCustomPasswordHash(config.GetAttr("custom_password_hash"))
	}

	if config.Type().HasAttribute("password_options") && !config.GetAttr("password_options").IsNull() {
		options.PasswordOptions = expandConnectionOptionsPasswordOptions(config.GetAttr("password_options"))
	}

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsPasswordOptions(config cty.Value) *management.PasswordOptions {
	var po *management.PasswordOptions
	config.ForEachElement(func(_ cty.Value, attrs cty.Value) (stop bool) {
		po = &management.PasswordOptions{
			Complexity:  expandPasswordOptionsComplexity(attrs.GetAttr("complexity")),
			ProfileData: expandPasswordOptionsProfileData(attrs.GetAttr("profile_data")),
			History:     expandPasswordOptionsHistory(attrs.GetAttr("history")),
			Dictionary:  expandPasswordOptionsDictionary(attrs.GetAttr("dictionary")),
		}
		return stop
	})
	return po
}

func expandPasswordOptionsComplexity(config cty.Value) *management.PasswordOptionsComplexity {
	var c *management.PasswordOptionsComplexity
	config.ForEachElement(func(_ cty.Value, attrs cty.Value) (stop bool) {
		c = &management.PasswordOptionsComplexity{
			MinLength:            value.Int(attrs.GetAttr("min_length")),
			CharacterTypes:       value.Strings(attrs.GetAttr("character_types")),
			CharacterTypeRule:    value.String(attrs.GetAttr("character_type_rule")),
			IdenticalCharacters:  value.String(attrs.GetAttr("identical_characters")),
			SequentialCharacters: value.String(attrs.GetAttr("sequential_characters")),
			MaxLengthExceeded:    value.String(attrs.GetAttr("max_length_exceeded")),
		}
		return stop
	})
	return c
}

func expandPasswordOptionsProfileData(config cty.Value) *management.PasswordOptionsProfileData {
	var p *management.PasswordOptionsProfileData
	config.ForEachElement(func(_ cty.Value, attrs cty.Value) (stop bool) {
		p = &management.PasswordOptionsProfileData{
			Active:        value.Bool(attrs.GetAttr("active")),
			BlockedFields: value.Strings(attrs.GetAttr("blocked_fields")),
		}
		return stop
	})
	return p
}

func expandPasswordOptionsHistory(config cty.Value) *management.PasswordOptionsHistory {
	var h *management.PasswordOptionsHistory
	config.ForEachElement(func(_ cty.Value, attrs cty.Value) (stop bool) {
		h = &management.PasswordOptionsHistory{
			Active: value.Bool(attrs.GetAttr("active")),
			Size:   value.Int(attrs.GetAttr("size")),
		}
		return stop
	})
	return h
}

func expandPasswordOptionsDictionary(config cty.Value) *management.PasswordOptionsDictionary {
	var d *management.PasswordOptionsDictionary
	config.ForEachElement(func(_ cty.Value, attrs cty.Value) (stop bool) {
		d = &management.PasswordOptionsDictionary{
			Active:  value.Bool(attrs.GetAttr("active")),
			Default: value.String(attrs.GetAttr("default")),
			Custom:  value.Strings(attrs.GetAttr("custom")),
		}
		return stop
	})
	return d
}

func expandConnectionOptionsGoogleOAuth2(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsGoogleOAuth2{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		AllowedAudiences:   value.Strings(config.GetAttr("allowed_audiences")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
		FreeformScopes:     expandConnectionOptionsFreeformScopes(data, config),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

// expandConnectionOptionsFreeformScopes sends the configured value, including an empty
// list that clears the scopes. When the configuration omits the attribute, the stored
// value is sent back, because the PATCH replaces options as a whole and would erase it.
func expandConnectionOptionsFreeformScopes(data *schema.ResourceData, config cty.Value) *[]string {
	if rawFreeformScopes := config.GetAttr("freeform_scopes"); !rawFreeformScopes.IsNull() {
		return value.Strings(rawFreeformScopes)
	}

	storedFreeformScopes := data.Get("options.0.freeform_scopes").(*schema.Set).List()
	if len(storedFreeformScopes) == 0 {
		return nil
	}

	freeformScopes := make([]string, 0, len(storedFreeformScopes))
	for _, scope := range storedFreeformScopes {
		freeformScopes = append(freeformScopes, scope.(string))
	}

	return &freeformScopes
}

func expandConnectionOptionsGoogleApps(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsGoogleApps{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		Domain:             value.String(config.GetAttr("domain")),
		TenantDomain:       value.String(config.GetAttr("tenant_domain")),
		EnableUsersAPI:     value.Bool(config.GetAttr("api_enable_users")),
		EnableGroupsAPI:    value.Bool(config.GetAttr("api_enable_groups")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
		DomainAliases:      value.Strings(config.GetAttr("domain_aliases")),
		LogoURL:            value.String(config.GetAttr("icon_url")),
	}

	if data.IsNewResource() {
		options.MapUserIDtoID = value.Bool(config.GetAttr("map_user_id_to_id"))
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsOAuth2(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsOAuth2{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		AuthorizationURL:   value.String(config.GetAttr("authorization_endpoint")),
		TokenURL:           value.String(config.GetAttr("token_endpoint")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
		LogoURL:            value.String(config.GetAttr("icon_url")),
		PKCEEnabled:        value.Bool(config.GetAttr("pkce_enabled")),
		Scripts:            value.MapOfStrings(config.GetAttr("scripts")),
		StrategyVersion:    value.Int(config.GetAttr("strategy_version")),
		Email:              value.Bool(config.GetAttr("email")),
		UseOauthSpecScope:  value.Bool(config.GetAttr("use_oauth_spec_scope")),
	}

	customHeadersConfig := config.GetAttr("custom_headers")

	if !customHeadersConfig.IsNull() {
		customHeaders := make(map[string]string)

		customHeadersConfig.ForEachElement(func(_ cty.Value, httpHeader cty.Value) (stop bool) {
			m := httpHeader.AsValueMap()
			customHeaders[m["header"].AsString()] = m["value"].AsString()
			return false
		})

		// Only set CustomHeaders if the map is not empty to avoid sending "{}" to the API.
		if len(customHeaders) > 0 {
			options.CustomHeaders = &customHeaders
		}
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsFacebook(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsFacebook{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsApple(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsApple{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		TeamID:             value.String(config.GetAttr("team_id")),
		KeyID:              value.String(config.GetAttr("key_id")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsLinkedin(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsLinkedin{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		StrategyVersion:    value.Int(config.GetAttr("strategy_version")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsSalesforce(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsSalesforce{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		CommunityBaseURL:   value.String(config.GetAttr("community_base_url")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsWindowsLive(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsWindowsLive{
		ClientID:           value.String(config.GetAttr("client_id")),
		ClientSecret:       clientSecretForOptions(data, config),
		StrategyVersion:    value.Int(config.GetAttr("strategy_version")),
		SetUserAttributes:  value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsSMS(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsSMS{
		Name:                 value.String(config.GetAttr("name")),
		From:                 value.String(config.GetAttr("from")),
		Syntax:               value.String(config.GetAttr("syntax")),
		Template:             value.String(config.GetAttr("template")),
		TwilioSID:            value.String(config.GetAttr("twilio_sid")),
		TwilioToken:          value.String(config.GetAttr("twilio_token")),
		MessagingServiceSID:  value.String(config.GetAttr("messaging_service_sid")),
		Provider:             value.String(config.GetAttr("provider")),
		GatewayURL:           value.String(config.GetAttr("gateway_url")),
		ForwardRequestInfo:   value.Bool(config.GetAttr("forward_request_info")),
		DisableSignup:        value.Bool(config.GetAttr("disable_signup")),
		BruteForceProtection: value.Bool(config.GetAttr("brute_force_protection")),
	}

	config.GetAttr("totp").ForEachElement(func(_ cty.Value, totp cty.Value) (stop bool) {
		options.OTP = &management.ConnectionOptionsOTP{
			TimeStep: value.Int(totp.GetAttr("time_step")),
			Length:   value.Int(totp.GetAttr("length")),
		}

		return stop
	})

	config.GetAttr("gateway_authentication").ForEachElement(func(_ cty.Value, auth cty.Value) (stop bool) {
		options.GatewayAuthentication = &management.ConnectionGatewayAuthentication{
			Method:              value.String(auth.GetAttr("method")),
			Subject:             value.String(auth.GetAttr("subject")),
			Audience:            value.String(auth.GetAttr("audience")),
			Secret:              value.String(auth.GetAttr("secret")),
			SecretBase64Encoded: value.Bool(auth.GetAttr("secret_base64_encoded")),
		}

		return stop
	})

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsEmail(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsEmail{
		Name:          value.String(config.GetAttr("name")),
		DisableSignup: value.Bool(config.GetAttr("disable_signup")),
		Email: &management.ConnectionOptionsEmailSettings{
			Syntax:  value.String(config.GetAttr("syntax")),
			From:    value.String(config.GetAttr("from")),
			Subject: value.String(config.GetAttr("subject")),
			Body:    value.String(config.GetAttr("template")),
		},
		BruteForceProtection: value.Bool(config.GetAttr("brute_force_protection")),
		SetUserAttributes:    value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs:   value.Strings(config.GetAttr("non_persistent_attrs")),
	}

	config.GetAttr("totp").ForEachElement(func(_ cty.Value, totp cty.Value) (stop bool) {
		options.OTP = &management.ConnectionOptionsOTP{
			TimeStep: value.Int(totp.GetAttr("time_step")),
			Length:   value.Int(totp.GetAttr("length")),
		}

		return stop
	})

	if authParamsMap := value.MapOfStrings(config.GetAttr("auth_params")); authParamsMap != nil {
		options.AuthParams = authParamsMap
	}

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsAD(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsAD{
		DomainAliases:                    value.Strings(config.GetAttr("domain_aliases")),
		TenantDomain:                     value.String(config.GetAttr("tenant_domain")),
		LogoURL:                          value.String(config.GetAttr("icon_url")),
		IPs:                              value.Strings(config.GetAttr("ips")),
		CertAuth:                         value.Bool(config.GetAttr("use_cert_auth")),
		Kerberos:                         value.Bool(config.GetAttr("use_kerberos")),
		DisableCache:                     value.Bool(config.GetAttr("disable_cache")),
		NonPersistentAttrs:               value.Strings(config.GetAttr("non_persistent_attrs")),
		BruteForceProtection:             value.Bool(config.GetAttr("brute_force_protection")),
		DisableSelfServiceChangePassword: value.Bool(config.GetAttr("disable_self_service_change_password")),
		StrategyVersion:                  value.Int(config.GetAttr("strategy_version")),
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsAzureAD(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsAzureAD{
		ClientID:            value.String(config.GetAttr("client_id")),
		ClientSecret:        clientSecretForOptions(data, config),
		AppID:               value.String(config.GetAttr("app_id")),
		Domain:              value.String(config.GetAttr("domain")),
		DomainAliases:       value.Strings(config.GetAttr("domain_aliases")),
		TenantDomain:        value.String(config.GetAttr("tenant_domain")),
		MaxGroupsToRetrieve: value.String(config.GetAttr("max_groups_to_retrieve")),
		UseWSFederation:     value.Bool(config.GetAttr("use_wsfed")),
		WAADProtocol:        value.String(config.GetAttr("waad_protocol")),
		UseCommonEndpoint:   value.Bool(config.GetAttr("waad_common_endpoint")),
		EnableUsersAPI:      value.Bool(config.GetAttr("api_enable_users")),
		LogoURL:             value.String(config.GetAttr("icon_url")),
		IdentityAPI:         value.String(config.GetAttr("identity_api")),
		NonPersistentAttrs:  value.Strings(config.GetAttr("non_persistent_attrs")),
		TrustEmailVerified:  value.String(config.GetAttr("should_trust_email_verified_connection")),
		StrategyVersion:     value.Int(config.GetAttr("strategy_version")),
		UserIDAttribute:     value.String(config.GetAttr("user_id_attribute")),
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, append(diagnostics, diag.FromErr(err)...)
}

func expandConnectionOptionsOIDC(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsOIDC{
		ClientID:                      value.String(config.GetAttr("client_id")),
		ClientSecret:                  clientSecretForOptions(data, config),
		TenantDomain:                  value.String(config.GetAttr("tenant_domain")),
		DomainAliases:                 value.Strings(config.GetAttr("domain_aliases")),
		LogoURL:                       value.String(config.GetAttr("icon_url")),
		DiscoveryURL:                  value.String(config.GetAttr("discovery_url")),
		AuthorizationEndpoint:         value.String(config.GetAttr("authorization_endpoint")),
		Issuer:                        value.String(config.GetAttr("issuer")),
		JWKSURI:                       value.String(config.GetAttr("jwks_uri")),
		Type:                          value.String(config.GetAttr("type")),
		SendBackChannelNonce:          value.Bool(config.GetAttr("send_back_channel_nonce")),
		UserInfoEndpoint:              value.String(config.GetAttr("userinfo_endpoint")),
		TokenEndpoint:                 value.String(config.GetAttr("token_endpoint")),
		SetUserAttributes:             value.String(config.GetAttr("set_user_root_attributes")),
		NonPersistentAttrs:            value.Strings(config.GetAttr("non_persistent_attrs")),
		TokenEndpointAuthMethod:       value.String(config.GetAttr("token_endpoint_auth_method")),
		TokenEndpointAuthSigningAlg:   value.String(config.GetAttr("token_endpoint_auth_signing_alg")),
		IDTokenSignedResponseAlgs:     nonEmptyStrings(config.GetAttr("id_token_signed_response_algs")),
		DPoPSigningAlg:                value.String(config.GetAttr("dpop_signing_alg")),
		TokenEndpointJwtcaAudFormat:   value.String(config.GetAttr("token_endpoint_jwtca_aud_format")),
		IDTokenSessionExpirySupported: value.Bool(config.GetAttr("id_token_session_expiry_supported")),
	}

	config.GetAttr("connection_settings").ForEachElement(func(_ cty.Value, config cty.Value) (stop bool) {
		options.ConnectionSettings = &management.ConnectionOptionsOIDCConnectionSettings{
			PKCE: value.String(config.GetAttr("pkce")),
		}

		return true
	})

	config.GetAttr("federated_connections_access_tokens").ForEachElement(func(_ cty.Value, config cty.Value) (stop bool) {
		options.FederatedConnectionsAccessTokens = &management.ConnectionOptionsOIDCFederatedConnectionsAccessTokens{
			Active: value.Bool(config.GetAttr("active")),
		}

		return true
	})

	var err error
	config.GetAttr("attribute_map").ForEachElement(func(_ cty.Value, config cty.Value) (stop bool) {
		options.AttributeMap = &management.ConnectionOptionsOIDCAttributeMap{
			UserInfoScope: value.String(config.GetAttr("userinfo_scope")),
			MappingMode:   value.String(config.GetAttr("mapping_mode")),
		}

		options.AttributeMap.Attributes, err = value.MapFromJSON(config.GetAttr("attributes"))

		return true
	})
	if err != nil {
		return nil, diag.FromErr(err)
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	options.OIDCMetadata, err = value.MapFromJSON(config.GetAttr("oidc_metadata"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	return options, diagnostics
}

func expandConnectionOptionsOkta(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsOkta{
		ClientID:                      value.String(config.GetAttr("client_id")),
		ClientSecret:                  clientSecretForOptions(data, config),
		Domain:                        value.String(config.GetAttr("domain")),
		DomainAliases:                 value.Strings(config.GetAttr("domain_aliases")),
		AuthorizationEndpoint:         value.String(config.GetAttr("authorization_endpoint")),
		Issuer:                        value.String(config.GetAttr("issuer")),
		JWKSURI:                       value.String(config.GetAttr("jwks_uri")),
		UserInfoEndpoint:              value.String(config.GetAttr("userinfo_endpoint")),
		TokenEndpoint:                 value.String(config.GetAttr("token_endpoint")),
		Type:                          value.String(config.GetAttr("type")),
		NonPersistentAttrs:            value.Strings(config.GetAttr("non_persistent_attrs")),
		SetUserAttributes:             value.String(config.GetAttr("set_user_root_attributes")),
		LogoURL:                       value.String(config.GetAttr("icon_url")),
		SendBackChannelNonce:          value.Bool(config.GetAttr("send_back_channel_nonce")),
		TokenEndpointAuthMethod:       value.String(config.GetAttr("token_endpoint_auth_method")),
		TokenEndpointAuthSigningAlg:   value.String(config.GetAttr("token_endpoint_auth_signing_alg")),
		DPoPSigningAlg:                value.String(config.GetAttr("dpop_signing_alg")),
		IDTokenSignedResponseAlgs:     nonEmptyStrings(config.GetAttr("id_token_signed_response_algs")),
		TokenEndpointJwtcaAudFormat:   value.String(config.GetAttr("token_endpoint_jwtca_aud_format")),
		IDTokenSessionExpirySupported: value.Bool(config.GetAttr("id_token_session_expiry_supported")),
	}

	config.GetAttr("connection_settings").ForEachElement(func(_ cty.Value, config cty.Value) (stop bool) {
		options.ConnectionSettings = &management.ConnectionOptionsOIDCConnectionSettings{
			PKCE: value.String(config.GetAttr("pkce")),
		}

		return true
	})

	var err error
	config.GetAttr("attribute_map").ForEachElement(func(_ cty.Value, config cty.Value) (stop bool) {
		options.AttributeMap = &management.ConnectionOptionsOIDCAttributeMap{
			UserInfoScope: value.String(config.GetAttr("userinfo_scope")),
			MappingMode:   value.String(config.GetAttr("mapping_mode")),
		}

		options.AttributeMap.Attributes, err = value.MapFromJSON(config.GetAttr("attributes"))

		return true
	})
	if err != nil {
		return nil, diag.FromErr(err)
	}

	if len(data.Get("options.0.scopes").(*schema.Set).List()) < 1 {
		return nil, diag.FromErr(fmt.Errorf("the scopes option is required for connection strategy %s", management.ConnectionStrategyOkta))
	}

	diagnostics := expandConnectionOptionsScopes(data, options)

	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	options.OIDCMetadata, err = value.MapFromJSON(config.GetAttr("oidc_metadata"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	return options, diagnostics
}

// nonEmptyStrings returns nil for a null OR empty list.
func nonEmptyStrings(v cty.Value) *[]string {
	if v.IsNull() || v.LengthInt() == 0 {
		return nil
	}

	return value.Strings(v)
}

func expandConnectionOptionsSAML(data *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsSAML{
		Debug:                       value.Bool(config.GetAttr("debug")),
		SigningCert:                 value.String(config.GetAttr("signing_cert")),
		ProtocolBinding:             value.String(config.GetAttr("protocol_binding")),
		TenantDomain:                value.String(config.GetAttr("tenant_domain")),
		DomainAliases:               value.Strings(config.GetAttr("domain_aliases")),
		SignInEndpoint:              value.String(config.GetAttr("sign_in_endpoint")),
		SignOutEndpoint:             value.String(config.GetAttr("sign_out_endpoint")),
		DisableSignOut:              value.Bool(config.GetAttr("disable_sign_out")),
		SignatureAlgorithm:          value.String(config.GetAttr("signature_algorithm")),
		DigestAglorithm:             value.String(config.GetAttr("digest_algorithm")),
		SignSAMLRequest:             value.Bool(config.GetAttr("sign_saml_request")),
		RequestTemplate:             value.String(config.GetAttr("request_template")),
		UserIDAttribute:             value.String(config.GetAttr("user_id_attribute")),
		LogoURL:                     value.String(config.GetAttr("icon_url")),
		NonPersistentAttrs:          value.Strings(config.GetAttr("non_persistent_attrs")),
		EntityID:                    value.String(config.GetAttr("entity_id")),
		MetadataXML:                 value.String(config.GetAttr("metadata_xml")),
		MetadataURL:                 value.String(config.GetAttr("metadata_url")),
		StrategyVersion:             value.Int(config.GetAttr("strategy_version")),
		GlobalTokenRevocationJWTIss: value.String(config.GetAttr("global_token_revocation_jwt_iss")),
		GlobalTokenRevocationJWTSub: value.String(config.GetAttr("global_token_revocation_jwt_sub")),
		DestinationURL:              value.String(config.GetAttr("destination_url")),
		RecipientURL:                value.String(config.GetAttr("recipient_url")),
		DiscoveryURL:                value.String(config.GetAttr("discovery_url")),
		AssertionDecryptionSettings: expandConnectionOptionsSAMLAssertionDecryptionSettings(config),
		ClientID:                    value.String(config.GetAttr("client_id")),
		ClientSecret:                clientSecretForOptions(data, config),
		TokenEndpointAuthMethod:     value.String(config.GetAttr("token_endpoint_auth_method")),
		TokenEndpointAuthSigningAlg: value.String(config.GetAttr("token_endpoint_auth_signing_alg")),
		TokenEndpointJwtcaAudFormat: value.String(config.GetAttr("token_endpoint_jwtca_aud_format")),
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	config.GetAttr("idp_initiated").ForEachElement(func(_ cty.Value, idp cty.Value) (stop bool) {
		options.IdpInitiated = &management.ConnectionOptionsSAMLIdpInitiated{
			Enabled:              value.Bool(idp.GetAttr("enabled")),
			ClientID:             value.String(idp.GetAttr("client_id")),
			ClientProtocol:       value.String(idp.GetAttr("client_protocol")),
			ClientAuthorizeQuery: value.String(idp.GetAttr("client_authorize_query")),
		}

		return stop
	})

	config.GetAttr("signing_key").ForEachElement(func(_ cty.Value, key cty.Value) (stop bool) {
		options.SigningKey = &management.ConnectionOptionsSAMLSigningKey{
			Cert: value.String(key.GetAttr("cert")),
			Key:  value.String(key.GetAttr("key")),
		}

		return stop
	})

	config.GetAttr("decryption_key").ForEachElement(func(_ cty.Value, key cty.Value) (stop bool) {
		options.DecryptionKey = &management.ConnectionOptionsSAMLDecryptionKey{
			Cert: value.String(key.GetAttr("cert")),
			Key:  value.String(key.GetAttr("key")),
		}

		return stop
	})

	var err error

	options.FieldsMap, err = value.MapFromJSON(config.GetAttr("fields_map"))
	diagnostics := diag.FromErr(err)

	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	options.OIDCMetadata, err = value.MapFromJSON(config.GetAttr("oidc_metadata"))
	diagnostics = append(diagnostics, diag.FromErr(err)...)

	return options, diagnostics
}

func expandConnectionOptionsADFS(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsADFS{
		TenantDomain:       value.String(config.GetAttr("tenant_domain")),
		DomainAliases:      value.Strings(config.GetAttr("domain_aliases")),
		LogoURL:            value.String(config.GetAttr("icon_url")),
		ADFSServer:         value.String(config.GetAttr("adfs_server")),
		FedMetadataXML:     value.String(config.GetAttr("fed_metadata_xml")),
		SignInEndpoint:     value.String(config.GetAttr("sign_in_endpoint")),
		EnableUsersAPI:     value.Bool(config.GetAttr("api_enable_users")),
		TrustEmailVerified: value.String(config.GetAttr("should_trust_email_verified_connection")),
		NonPersistentAttrs: value.Strings(config.GetAttr("non_persistent_attrs")),
		StrategyVersion:    value.Int(config.GetAttr("strategy_version")),
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsPingFederate(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsPingFederate{
		SigningCert:         value.String(config.GetAttr("signing_cert")),
		LogoURL:             value.String(config.GetAttr("icon_url")),
		TenantDomain:        value.String(config.GetAttr("tenant_domain")),
		DomainAliases:       value.Strings(config.GetAttr("domain_aliases")),
		SignInEndpoint:      value.String(config.GetAttr("sign_in_endpoint")),
		DigestAlgorithm:     value.String(config.GetAttr("digest_algorithm")),
		SignSAMLRequest:     value.Bool(config.GetAttr("sign_saml_request")),
		SignatureAlgorithm:  value.String(config.GetAttr("signature_algorithm")),
		PingFederateBaseURL: value.String(config.GetAttr("ping_federate_base_url")),
		NonPersistentAttrs:  value.Strings(config.GetAttr("non_persistent_attrs")),

		AssertionDecryptionSettings: expandConnectionOptionsSAMLAssertionDecryptionSettings(config),
	}

	options.SetUserAttributes = value.String(config.GetAttr("set_user_root_attributes"))
	if options.GetSetUserAttributes() == "on_each_login" {
		options.SetUserAttributes = nil // This needs to be omitted to have the toggle enabled in the UI.
	}

	config.GetAttr("idp_initiated").ForEachElement(func(_ cty.Value, idp cty.Value) (stop bool) {
		options.IdpInitiated = &management.ConnectionOptionsSAMLIdpInitiated{
			Enabled:              value.Bool(idp.GetAttr("enabled")),
			ClientID:             value.String(idp.GetAttr("client_id")),
			ClientProtocol:       value.String(idp.GetAttr("client_protocol")),
			ClientAuthorizeQuery: value.String(idp.GetAttr("client_authorize_query")),
		}

		return stop
	})

	var err error
	options.UpstreamParams, err = value.MapFromJSON(config.GetAttr("upstream_params"))

	return options, diag.FromErr(err)
}

func expandConnectionOptionsSAMLAssertionDecryptionSettings(
	config cty.Value,
) *management.ConnectionOptionsSAMLAssertionDecryptionSettings {
	var settings *management.ConnectionOptionsSAMLAssertionDecryptionSettings

	settingsConfig := config.GetAttr("assertion_decryption_settings")
	if settingsConfig.IsNull() {
		return nil
	}

	settingsConfig.ForEachElement(func(_ cty.Value, cfg cty.Value) (stop bool) {
		settings = &management.ConnectionOptionsSAMLAssertionDecryptionSettings{
			AlgorithmProfile:    value.String(cfg.GetAttr("algorithm_profile")),
			AlgorithmExceptions: value.Strings(cfg.GetAttr("algorithm_exceptions")),
		}

		return stop
	})

	return settings
}

func expandConnectionOptionsOAuth1(_ *schema.ResourceData, config cty.Value) (interface{}, diag.Diagnostics) {
	options := &management.ConnectionOptionsOAuth1{
		ConsumerKey:          value.String(config.GetAttr("consumer_key")),
		ConsumerSecret:       value.String(config.GetAttr("consumer_secret")),
		RequestTokenURL:      value.String(config.GetAttr("request_token_url")),
		AccessTokenURL:       value.String(config.GetAttr("access_token_url")),
		UserAuthorizationURL: value.String(config.GetAttr("user_authorization_url")),
		SessionKey:           value.String(config.GetAttr("session_key")),
		SignatureMethod:      value.String(config.GetAttr("signature_method")),
		Scripts:              value.MapOfStrings(config.GetAttr("scripts")),
	}

	customHeadersConfig := config.GetAttr("custom_headers")

	if !customHeadersConfig.IsNull() {
		customHeaders := make(map[string]string)

		customHeadersConfig.ForEachElement(func(_ cty.Value, httpHeader cty.Value) (stop bool) {
			m := httpHeader.AsValueMap()
			customHeaders[m["header"].AsString()] = m["value"].AsString()
			return false
		})

		// Only set CustomHeaders if the map is not empty to avoid sending "{}" to the API.
		if len(customHeaders) > 0 {
			options.CustomHeaders = &customHeaders
		}
	}
	return options, nil
}

// expandConnectionOptionsScopes returns a warning for each configured scope that the options
// type cannot set. Such a scope is not sent, so every plan shows it as a change.
func expandConnectionOptionsScopes(data *schema.ResourceData, options scoper) diag.Diagnostics {
	_, scopesToDisable := value.Difference(data, "options.0.scopes")
	for _, scope := range scopesToDisable {
		options.SetScopes(false, scope.(string))
	}

	scopesToEnable := data.Get("options.0.scopes").(*schema.Set).List()
	for _, scope := range scopesToEnable {
		options.SetScopes(true, scope.(string))
	}

	scopesEnabled := options.Scopes()
	strategy := data.Get("strategy").(string)

	var diagnostics diag.Diagnostics
	for _, scope := range scopesToEnable {
		if !isScopeEnabled(scopesEnabled, scope.(string)) {
			diagnostics = append(diagnostics, unsupportedScopeWarning(strategy, scope.(string)))
		}
	}

	return diagnostics
}

// isScopeEnabled reports whether every scope in a configured entry is in the enabled scopes.
// The oauth2, oidc and okta strategies store scopes as one space-delimited string, so an
// entry such as "openid profile" enables two scopes.
func isScopeEnabled(scopesEnabled []string, entry string) bool {
	scopes := strings.Fields(entry)
	if len(scopes) == 0 {
		return false
	}

	for _, scope := range scopes {
		if !slices.Contains(scopesEnabled, scope) {
			return false
		}
	}

	return true
}

func unsupportedScopeWarning(strategy, scope string) diag.Diagnostic {
	detail := fmt.Sprintf(
		"%q is not a permission that can be set in options.scopes for strategy %q. "+
			"It is not sent to Auth0, so every plan shows it as a change.",
		scope, strategy,
	)
	if strategy == management.ConnectionStrategyGoogleOAuth2 {
		detail += " To request a custom Google scope, set it in options.freeform_scopes."
	}

	return diag.Diagnostic{
		Severity:      diag.Warning,
		Summary:       "Unsupported connection scope",
		Detail:        detail,
		AttributePath: cty.GetAttrPath("options").IndexInt(0).GetAttr("scopes"),
	}
}

// passThroughUnconfigurableConnectionOptions ensures that read-only connection options
// set by external services do not get removed from the connection resource.
//
// This is necessary because the "/api/v2/connections/{id}" endpoint does not follow usual
// PATCH behavior, the 'options' property is entirely replaced by the payload object.
func passThroughUnconfigurableConnectionOptions(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	strategy string,
	connection *management.Connection,
) error {
	var err error

	switch strategy {
	case management.ConnectionStrategyAD:
		err = passThroughUnconfigurableConnectionOptionsAD(ctx, api, connectionID, connection)
	case management.ConnectionStrategyAzureAD:
		err = passThroughUnconfigurableConnectionOptionsAzureAD(ctx, api, connectionID, connection)
	case management.ConnectionStrategySAML:
		err = passThroughUnconfigurableConnectionOptionsSAML(ctx, api, connectionID, connection)
	case management.ConnectionStrategyADFS:
		err = passThroughUnconfigurableConnectionOptionsADFS(ctx, api, connectionID, connection)
	case management.ConnectionStrategyPingFederate:
		err = passThroughUnconfigurableConnectionOptionsPingFederate(ctx, api, connectionID, connection)
	case management.ConnectionStrategyGoogleApps:
		err = passThroughUnconfigurableConnectionOptionsGoogleApps(ctx, api, connectionID, connection)
	}

	return err
}

func passThroughUnconfigurableConnectionOptionsAD(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsAD)

	expandedOptions := connection.Options.(*management.ConnectionOptionsAD)
	expandedOptions.Thumbprints = existingOptions.Thumbprints
	expandedOptions.Certs = existingOptions.Certs
	expandedOptions.AgentIP = existingOptions.AgentIP
	expandedOptions.AgentVersion = existingOptions.AgentVersion
	expandedOptions.AgentMode = existingOptions.AgentMode

	connection.Options = expandedOptions

	return nil
}

func passThroughUnconfigurableConnectionOptionsAzureAD(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsAzureAD)

	expandedOptions := connection.Options.(*management.ConnectionOptionsAzureAD)
	expandedOptions.Thumbprints = existingOptions.Thumbprints
	expandedOptions.AppDomain = existingOptions.AppDomain
	expandedOptions.CertRolloverNotification = existingOptions.CertRolloverNotification
	expandedOptions.Granted = existingOptions.Granted
	expandedOptions.TenantID = existingOptions.TenantID

	connection.Options = expandedOptions

	return nil
}

func passThroughUnconfigurableConnectionOptionsADFS(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsADFS)

	expandedOptions := connection.Options.(*management.ConnectionOptionsADFS)
	expandedOptions.Thumbprints = existingOptions.Thumbprints
	expandedOptions.CertRolloverNotification = existingOptions.CertRolloverNotification
	expandedOptions.EntityID = existingOptions.EntityID
	expandedOptions.PreviousThumbprints = existingOptions.PreviousThumbprints

	connection.Options = expandedOptions

	return nil
}

func passThroughUnconfigurableConnectionOptionsSAML(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsSAML)

	expandedOptions := connection.Options.(*management.ConnectionOptionsSAML)
	expandedOptions.Thumbprints = existingOptions.Thumbprints
	expandedOptions.BindingMethod = existingOptions.BindingMethod
	expandedOptions.CertRolloverNotification = existingOptions.CertRolloverNotification
	expandedOptions.AgentIP = existingOptions.AgentIP
	expandedOptions.AgentVersion = existingOptions.AgentVersion
	expandedOptions.AgentMode = existingOptions.AgentMode
	expandedOptions.ExtGroups = existingOptions.ExtGroups
	expandedOptions.ExtProfile = existingOptions.ExtProfile

	// The API removes these settings when they are not in the PATCH body.
	if expandedOptions.AssertionDecryptionSettings == nil {
		expandedOptions.AssertionDecryptionSettings = existingOptions.AssertionDecryptionSettings
	}

	connection.Options = expandedOptions

	return nil
}

func passThroughUnconfigurableConnectionOptionsPingFederate(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsPingFederate)

	expandedOptions := connection.Options.(*management.ConnectionOptionsPingFederate)
	expandedOptions.APIEnableUsers = existingOptions.APIEnableUsers
	expandedOptions.SignOutEndpoint = existingOptions.SignOutEndpoint
	expandedOptions.Subject = existingOptions.Subject
	expandedOptions.DisableSignout = existingOptions.DisableSignout
	expandedOptions.UserIDAttribute = existingOptions.UserIDAttribute
	expandedOptions.Debug = existingOptions.Debug
	expandedOptions.ProtocolBinding = existingOptions.ProtocolBinding
	expandedOptions.RequestTemplate = existingOptions.RequestTemplate
	expandedOptions.Thumbprints = existingOptions.Thumbprints
	expandedOptions.BindingMethod = existingOptions.BindingMethod
	expandedOptions.Expires = existingOptions.Expires
	expandedOptions.MetadataURL = existingOptions.MetadataURL
	expandedOptions.FieldsMap = existingOptions.FieldsMap
	expandedOptions.MetadataXML = existingOptions.MetadataXML
	expandedOptions.EntityID = existingOptions.EntityID
	expandedOptions.CertRolloverNotification = existingOptions.CertRolloverNotification
	expandedOptions.SigningKey = existingOptions.SigningKey
	expandedOptions.DecryptionKey = existingOptions.DecryptionKey
	expandedOptions.AgentIP = existingOptions.AgentIP
	expandedOptions.AgentVersion = existingOptions.AgentVersion
	expandedOptions.AgentMode = existingOptions.AgentMode
	expandedOptions.ExtGroups = existingOptions.ExtGroups
	expandedOptions.ExtProfile = existingOptions.ExtProfile

	// The API removes these settings when they are not in the PATCH body.
	if expandedOptions.AssertionDecryptionSettings == nil {
		expandedOptions.AssertionDecryptionSettings = existingOptions.AssertionDecryptionSettings
	}

	connection.Options = expandedOptions

	return nil
}

func passThroughUnconfigurableConnectionOptionsGoogleApps(
	ctx context.Context,
	api *management.Management,
	connectionID string,
	connection *management.Connection,
) error {
	existingConnection, err := api.Connection.Read(ctx, connectionID)
	if err != nil {
		return err
	}

	if existingConnection.Options == nil {
		return nil
	}

	existingOptions := existingConnection.Options.(*management.ConnectionOptionsGoogleApps)

	expandedOptions := connection.Options.(*management.ConnectionOptionsGoogleApps)
	expandedOptions.AdminAccessToken = existingOptions.AdminAccessToken
	expandedOptions.AdminRefreshToken = existingOptions.AdminRefreshToken
	expandedOptions.AdminAccessTokenExpiresIn = existingOptions.AdminAccessTokenExpiresIn
	expandedOptions.HandleLoginFromSocial = existingOptions.HandleLoginFromSocial

	connection.Options = expandedOptions

	return nil
}

// checkForUnmanagedConfigurationSecrets is used to assess keys diff because values are sent back encrypted.
func checkForUnmanagedConfigurationSecrets(configFromTF, configFromAPI map[string]string) diag.Diagnostics {
	var warnings diag.Diagnostics

	for key := range configFromAPI {
		if _, ok := configFromTF[key]; !ok {
			warnings = append(warnings, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Unmanaged Configuration Secret",
				Detail: fmt.Sprintf("Detected a configuration secret not managed through terraform: %q. "+
					"If you proceed, this configuration secret will get deleted. It is required to "+
					"add this configuration secret to your custom database settings to "+
					"prevent unintentionally destructive results.",
					key,
				),
				AttributePath: cty.Path{cty.GetAttrStep{Name: "options.configuration"}},
			})
		}
	}

	return warnings
}

func expandSCIMConfigurationMapping(data *schema.ResourceData) *[]management.SCIMConfigurationMapping {
	srcMapping := data.Get("mapping").(*schema.Set)
	mapping := make([]management.SCIMConfigurationMapping, 0, srcMapping.Len())
	for _, item := range srcMapping.List() {
		srcMap := item.(map[string]interface{})
		mapping = append(mapping, management.SCIMConfigurationMapping{
			Auth0: auth0.String(srcMap["auth0"].(string)),
			SCIM:  auth0.String(srcMap["scim"].(string)),
		})
	}

	return &mapping
}

func expandSCIMConfiguration(data *schema.ResourceData) *management.SCIMConfiguration {
	cfg := data.GetRawConfig()
	scimConfiguration := &management.SCIMConfiguration{}
	if !cfg.GetAttr("user_id_attribute").IsNull() {
		scimConfiguration.UserIDAttribute = auth0.String(data.Get("user_id_attribute").(string))
	}
	if !cfg.GetAttr("mapping").IsNull() && cfg.GetAttr("mapping").AsValueSet().Length() > 0 {
		scimConfiguration.Mapping = expandSCIMConfigurationMapping(data)
	}

	if scimConfiguration.Mapping != nil || scimConfiguration.UserIDAttribute != nil {
		return scimConfiguration
	}

	return nil
}

func expandDirectoryMapping(data *schema.ResourceData) []*managementv3.DirectoryProvisioningMappingItem {
	srcMapping := data.Get("mapping").(*schema.Set)
	mapping := make([]*managementv3.DirectoryProvisioningMappingItem, 0, srcMapping.Len())
	for _, item := range srcMapping.List() {
		srcMap := item.(map[string]interface{})
		mappingItem := &managementv3.DirectoryProvisioningMappingItem{}
		mappingItem.SetAuth0(srcMap["auth0"].(string))
		mappingItem.SetIdp(srcMap["idp"].(string))
		mapping = append(mapping, mappingItem)
	}

	return mapping
}

func expandDirectory(data *schema.ResourceData) *managementv3.CreateDirectoryProvisioningRequestContent {
	cfg := data.GetRawConfig()
	directoryConfig := &managementv3.CreateDirectoryProvisioningRequestContent{}

	if !cfg.GetAttr("mapping").IsNull() && cfg.GetAttr("mapping").AsValueSet().Length() > 0 {
		mapping := expandDirectoryMapping(data)
		directoryConfig.SetMapping(mapping)
	}

	if !cfg.GetAttr("synchronize_automatically").IsNull() {
		syncAuto := data.Get("synchronize_automatically").(bool)
		directoryConfig.SetSynchronizeAutomatically(&syncAuto)
	}

	if !cfg.GetAttr("synchronize_groups").IsNull() {
		syncGroups := managementv3.SynchronizeGroupsEnum(data.Get("synchronize_groups").(string))
		directoryConfig.SetSynchronizeGroups(&syncGroups)
	}

	return directoryConfig
}

func expandDirectoryUpdate(data *schema.ResourceData) *managementv3.UpdateDirectoryProvisioningRequestContent {
	cfg := data.GetRawConfig()
	directoryConfig := &managementv3.UpdateDirectoryProvisioningRequestContent{}

	if !cfg.GetAttr("mapping").IsNull() && cfg.GetAttr("mapping").AsValueSet().Length() > 0 {
		mapping := expandDirectoryMapping(data)
		directoryConfig.SetMapping(mapping)
	}

	if !cfg.GetAttr("synchronize_automatically").IsNull() {
		syncAuto := data.Get("synchronize_automatically").(bool)
		directoryConfig.SetSynchronizeAutomatically(&syncAuto)
	}

	if !cfg.GetAttr("synchronize_groups").IsNull() {
		syncGroups := managementv3.SynchronizeGroupsEnum(data.Get("synchronize_groups").(string))
		directoryConfig.SetSynchronizeGroups(&syncGroups)
	}

	return directoryConfig
}

// expandDirectorySynchronizedGroupsCreate builds the payloads for whichever attribute is declared.
func expandDirectorySynchronizedGroupsCreate(data *schema.ResourceData) []*managementv3.SynchronizedGroupPayload {
	if groupIDs := groupIDsIn(data.Get("group_ids")); len(groupIDs) > 0 {
		return groupsWithOnlyID(groupIDs)
	}

	if groups := desiredGroupsInConfig(data); len(groups) > 0 {
		return groups
	}

	return []*managementv3.SynchronizedGroupPayload{}
}

// directorySynchronizedGroupsUpdate is the delta an update writes.
type directorySynchronizedGroupsUpdate struct {
	add    []*managementv3.SynchronizedGroupPayload
	remove []string
}

// expandDirectorySynchronizedGroupsUpdate writes only the difference, so adding one group to a
// directory of 800 sends one rather than re-sending all 801 through a replace. A group whose metadata
// changed is removed and added back, since the add is what carries metadata.
func expandDirectorySynchronizedGroupsUpdate(data *schema.ResourceData) directorySynchronizedGroupsUpdate {
	// These contain ids from both `group_ids` and `groups`.
	existedGroupIDs, desiredGroupIDs := groupIDsChange(data)
	newGroupIDs, staleGroupIDs := diffGroupIDs(existedGroupIDs, desiredGroupIDs)
	update := directorySynchronizedGroupsUpdate{remove: staleGroupIDs}

	isNew := make(map[string]struct{}, len(newGroupIDs))
	for _, groupID := range newGroupIDs {
		isNew[groupID] = struct{}{}
	}

	// It containes only config entries of `groups` as only those can have metadata.
	desiredGroups := make(map[string]*managementv3.SynchronizedGroupPayload)
	for _, group := range desiredGroupsInConfig(data) {
		desiredGroups[group.GetID()] = group
	}
	// It containes only state entries of `groups` as only those can have metadata.
	existedGroups := existedGroupsInState(data)

	for _, groupID := range desiredGroupIDs {
		group, desired := desiredGroups[groupID]
		if !desired {
			group = &managementv3.SynchronizedGroupPayload{ID: groupID}
		}

		if _, added := isNew[groupID]; !added {
			if !metadataDiffers(group, existedGroups[groupID]) {
				continue
			}

			update.remove = append(update.remove, groupID)
		}

		update.add = append(update.add, group)
	}

	return update
}

// desiredGroupsInConfig builds a payload for each `groups` block the configuration holds.
func desiredGroupsInConfig(data *schema.ResourceData) []*managementv3.SynchronizedGroupPayload {
	rawConfig := data.GetRawConfig()
	if rawConfig.IsNull() {
		return nil
	}

	rawGroups := rawConfig.GetAttr("groups")
	if rawGroups.IsNull() {
		return nil
	}

	groups := make([]*managementv3.SynchronizedGroupPayload, 0, rawGroups.LengthInt())

	for _, rawGroup := range rawGroups.AsValueSlice() {
		groups = append(groups, &managementv3.SynchronizedGroupPayload{
			ID:                 *value.String(rawGroup.GetAttr("id")),
			Name:               value.String(rawGroup.GetAttr("name")),
			Email:              value.String(rawGroup.GetAttr("email")),
			DirectMembersCount: value.Int(rawGroup.GetAttr("direct_members_count")),
		})
	}

	return groups
}

func groupsWithOnlyID(groupIDs []string) []*managementv3.SynchronizedGroupPayload {
	groups := make([]*managementv3.SynchronizedGroupPayload, 0, len(groupIDs))

	for _, groupID := range groupIDs {
		groups = append(groups, &managementv3.SynchronizedGroupPayload{ID: groupID})
	}

	return groups
}

// mergeGroupIDs collects the IDs held by both attributes. The two conflict in configuration, so at
// most one ever contributes.
func mergeGroupIDs(rawGroupIDs interface{}, rawGroups interface{}) []string {
	return append(groupIDsIn(rawGroupIDs), groupIDsIn(rawGroups)...)
}

// groupIDsIn collects the group IDs the `group_ids` or `groups` set holds, whose members are a plain
// ID and an object carrying one, respectively.
func groupIDsIn(rawGroups interface{}) []string {
	groupIDs := make([]string, 0)

	groups, ok := rawGroups.(*schema.Set)
	if !ok {
		return groupIDs
	}

	for _, rawGroup := range groups.List() {
		var groupID string

		switch group := rawGroup.(type) {
		case string:
			groupID = group
		case map[string]interface{}:
			groupID, _ = group["id"].(string)
		}

		if groupID != "" {
			groupIDs = append(groupIDs, groupID)
		}
	}

	return groupIDs
}
