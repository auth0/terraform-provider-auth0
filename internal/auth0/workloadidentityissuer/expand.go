package workloadidentityissuer

import (
	"github.com/auth0/go-auth0"
	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/value"
)

func expandWorkloadIdentityIssuerCreate(data *schema.ResourceData) (*management.CreateWorkloadIdentityIssuerRequestContent, error) {
	cfg := data.GetRawConfig()

	request := &management.CreateWorkloadIdentityIssuerRequestContent{
		DisplayName: value.String(cfg.GetAttr("display_name")),
		Issuer:      auth0.StringValue(value.String(cfg.GetAttr("issuer"))),
		JwksURI:     auth0.StringValue(value.String(cfg.GetAttr("jwks_uri"))),
	}

	// Mappings are sent only when they are in the configuration. Otherwise Auth0 sets the default mapping.
	mappings, err := expandMappings(data)
	if err != nil {
		return nil, err
	}

	if len(mappings) > 0 {
		request.Mappings = &mappings
	}

	return request, nil
}

func expandWorkloadIdentityIssuerUpdate(data *schema.ResourceData) (*management.UpdateWorkloadIdentityIssuerRequestContent, error) {
	cfg := data.GetRawConfig()

	request := &management.UpdateWorkloadIdentityIssuerRequestContent{}

	if data.HasChange("display_name") {
		// A null display name clears the value in Auth0.
		displayName := value.String(cfg.GetAttr("display_name"))
		request.SetDisplayName(&displayName)
	}

	if data.HasChange("issuer") {
		request.SetIssuer(value.String(cfg.GetAttr("issuer")))
	}

	if data.HasChange("jwks_uri") {
		request.SetJwksURI(value.String(cfg.GetAttr("jwks_uri")))
	}

	// The mappings are computed, so this change exists only when the configuration sets them.
	if data.HasChange("mappings") {
		mappings, err := expandMappings(data)
		if err != nil {
			return nil, err
		}

		mappingsPointer := &mappings
		request.SetMappings(&mappingsPointer)
	}

	return request, nil
}

// expandMappings checks the subject mapping again, because the plan-time check in validateMappings
// is skipped when a value is not known during the plan.
func expandMappings(data *schema.ResourceData) (management.WorkloadIdentityIssuerRequestMappings, error) {
	set, ok := data.Get("mappings").(*schema.Set)
	if !ok || set.Len() == 0 {
		return nil, nil
	}

	hasSubjectMapping := false
	mappings := make(management.WorkloadIdentityIssuerRequestMappings, 0, set.Len())
	for _, item := range set.List() {
		raw := item.(map[string]interface{})
		mapping := &management.WorkloadIdentityIssuerRequestMapping{
			SourceClaim: raw["source_claim"].(string),
			TargetClaim: raw["target_claim"].(string),
		}

		hasSubjectMapping = hasSubjectMapping || mapping.TargetClaim == subjectClaim
		mappings = append(mappings, mapping)
	}

	if !hasSubjectMapping {
		return nil, errMissingSubjectMapping
	}

	return mappings, nil
}
