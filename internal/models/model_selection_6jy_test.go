package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyJSONAliasValidation(t *testing.T) {
	for _, input := range []string{
		`{"model":"future/model","opencodeModel":"future/model","provider":"future","opencodeProvider":"future"}`,
		`{"model":"future/model"}`,
	} {
		var request RunRequest
		require.NoError(t, json.Unmarshal([]byte(input), &request))
		require.Equal(t, "future/model", request.OpenCodeModel)
		var config RunConfig
		require.NoError(t, json.Unmarshal([]byte(input), &config))
		require.Equal(t, request.OpenCodeModel, config.OpenCodeModel)
		require.Equal(t, request.OpenCodeProvider, config.OpenCodeProvider)
		encoded, err := json.Marshal(config)
		require.NoError(t, err)
		var fields map[string]any
		require.NoError(t, json.Unmarshal(encoded, &fields))
		require.NotContains(t, fields, "model")
		require.NotContains(t, fields, "provider")
	}
	for _, input := range []string{
		`{"model":"one","opencodeModel":"two"}`,
		`{"provider":"one","opencodeProvider":"two"}`,
		`{"model":42}`, `{"provider":false}`,
	} {
		var request RunRequest
		require.Error(t, json.Unmarshal([]byte(input), &request))
		var config RunConfig
		require.Error(t, json.Unmarshal([]byte(input), &config))
	}
}
