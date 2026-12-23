package workloadidentityissuer

import (
	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/value"
)

func flattenWorkloadIdentityIssuer(data *schema.ResourceData, issuer *management.WorkloadIdentityIssuer) diag.Diagnostics {
	result := multierror.Append(
		data.Set("display_name", issuer.GetDisplayName()),
		data.Set("issuer", issuer.GetIssuer()),
		data.Set("jwks_uri", issuer.GetJwksURI()),
		data.Set("mappings", flattenMappings(issuer.GetMappings())),
		data.Set("created_at", value.FormatTime(issuer.GetCreatedAt())),
		data.Set("updated_at", value.FormatTime(issuer.GetUpdatedAt())),
	)

	return diag.FromErr(result.ErrorOrNil())
}

func flattenMappings(mappings management.WorkloadIdentityIssuerMappings) []interface{} {
	result := make([]interface{}, 0, len(mappings))
	for _, mapping := range mappings {
		if mapping == nil {
			continue
		}

		result = append(result, map[string]interface{}{
			"source_claim": mapping.GetSourceClaim(),
			"target_claim": mapping.GetTargetClaim(),
		})
	}

	return result
}
