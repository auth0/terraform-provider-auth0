package workloadidentityissuer

import (
	"testing"
	"time"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlattenWorkloadIdentityIssuer(t *testing.T) {
	createdAt := time.Date(2026, 11, 30, 6, 54, 53, 0, time.UTC)
	issuerID := "wii_123"
	displayName := "GitHub"

	issuer := &management.WorkloadIdentityIssuer{
		ID:          &issuerID,
		DisplayName: &displayName,
		Issuer:      "https://issuer.example.com",
		JwksURI:     "https://issuer.example.com/jwks.json",
		Mappings: management.WorkloadIdentityIssuerMappings{
			{SourceClaim: "repository", TargetClaim: "repo"},
			nil,
			{SourceClaim: "sub", TargetClaim: "subject"},
		},
		CreatedAt: &createdAt,
		UpdatedAt: &createdAt,
	}

	data := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{})

	diagnostics := flattenWorkloadIdentityIssuer(data, issuer)
	require.False(t, diagnostics.HasError())

	assert.Equal(t, "GitHub", data.Get("display_name"))
	assert.Equal(t, "https://issuer.example.com", data.Get("issuer"))
	assert.Equal(t, "https://issuer.example.com/jwks.json", data.Get("jwks_uri"))
	assert.Equal(t, "2026-11-30T06:54:53Z", data.Get("created_at"))
	assert.Equal(t, 2, data.Get("mappings").(*schema.Set).Len())
}

func TestFlattenMappings(t *testing.T) {
	assert.Empty(t, flattenMappings(nil))

	mappings := flattenMappings(management.WorkloadIdentityIssuerMappings{
		{SourceClaim: "sub", TargetClaim: "subject"},
	})

	assert.Equal(t, []interface{}{
		map[string]interface{}{"source_claim": "sub", "target_claim": "subject"},
	}, mappings)
}
