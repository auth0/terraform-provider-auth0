package workloadidentityissuer

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/stretchr/testify/assert"
)

func mappingsValue(targets ...cty.Value) cty.Value {
	mappingType := cty.Object(map[string]cty.Type{
		"source_claim": cty.String,
		"target_claim": cty.String,
	})

	if len(targets) == 0 {
		return cty.SetValEmpty(mappingType)
	}

	elements := make([]cty.Value, 0, len(targets))
	for _, target := range targets {
		elements = append(elements, cty.ObjectVal(map[string]cty.Value{
			"source_claim": cty.StringVal("claim"),
			"target_claim": target,
		}))
	}

	return cty.SetVal(elements)
}

func TestCheckSubjectMapping(t *testing.T) {
	mappingType := cty.Object(map[string]cty.Type{
		"source_claim": cty.String,
		"target_claim": cty.String,
	})

	t.Run("null mappings are valid", func(t *testing.T) {
		assert.NoError(t, checkSubjectMapping(cty.NullVal(cty.Set(mappingType))))
	})

	t.Run("unknown mappings are valid", func(t *testing.T) {
		assert.NoError(t, checkSubjectMapping(cty.UnknownVal(cty.Set(mappingType))))
	})

	t.Run("empty mappings are valid", func(t *testing.T) {
		assert.NoError(t, checkSubjectMapping(mappingsValue()))
	})

	t.Run("a subject mapping is valid", func(t *testing.T) {
		assert.NoError(t, checkSubjectMapping(mappingsValue(cty.StringVal("repo"), cty.StringVal("subject"))))
	})

	t.Run("an unknown target is valid", func(t *testing.T) {
		assert.NoError(t, checkSubjectMapping(mappingsValue(cty.UnknownVal(cty.String))))
	})

	t.Run("no subject mapping is an error", func(t *testing.T) {
		err := checkSubjectMapping(mappingsValue(cty.StringVal("repo")))
		assert.EqualError(t, err, "`mappings` must contain one mapping with `target_claim` set to \"subject\"")
	})
}
