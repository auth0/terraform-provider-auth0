package workloadidentityissuer

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandMappings(t *testing.T) {
	t.Run("returns nil when no mappings are set", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{
			"issuer":   "https://issuer.example.com",
			"jwks_uri": "https://issuer.example.com/jwks.json",
		})

		mappings, err := expandMappings(data)

		require.NoError(t, err)
		assert.Nil(t, mappings)
	})

	t.Run("returns every mapping of the set", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{
			"issuer":   "https://issuer.example.com",
			"jwks_uri": "https://issuer.example.com/jwks.json",
			"mappings": []interface{}{
				map[string]interface{}{"source_claim": "sub", "target_claim": "subject"},
				map[string]interface{}{"source_claim": "repository", "target_claim": "repo"},
			},
		})

		mappings, err := expandMappings(data)

		require.NoError(t, err)
		require.Len(t, mappings, 2)

		pairs := make([][2]string, 0, len(mappings))
		for _, mapping := range mappings {
			pairs = append(pairs, [2]string{mapping.SourceClaim, mapping.TargetClaim})
		}
		assert.ElementsMatch(t, [][2]string{{"sub", "subject"}, {"repository", "repo"}}, pairs)
	})

	t.Run("returns an error when no mapping targets the subject claim", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{
			"issuer":   "https://issuer.example.com",
			"jwks_uri": "https://issuer.example.com/jwks.json",
			"mappings": []interface{}{
				map[string]interface{}{"source_claim": "repository", "target_claim": "repo"},
			},
		})

		mappings, err := expandMappings(data)

		assert.ErrorIs(t, err, errMissingSubjectMapping)
		assert.Nil(t, mappings)
	})
}
