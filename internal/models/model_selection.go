package models

import (
	"encoding/json"
	"fmt"
)

// ResolveModelSelection maps config aliases to the API's OpenCode fields without
// changing opaque server identifiers. Conflicting aliases must not select silently.
func ResolveModelSelection(model, provider, modelAlias, providerAlias string) (string, string, error) {
	if model != "" && modelAlias != "" && model != modelAlias {
		return "", "", fmt.Errorf("model and opencodeModel conflict")
	}
	if provider != "" && providerAlias != "" && provider != providerAlias {
		return "", "", fmt.Errorf("provider and opencodeProvider conflict")
	}
	if model == "" {
		model = modelAlias
	}
	if provider == "" {
		provider = providerAlias
	}
	return model, provider, nil
}

func (r *RunRequest) UnmarshalJSON(data []byte) error {
	type plain RunRequest
	decoded := struct {
		*plain
		Model    string `json:"model"`
		Provider string `json:"provider"`
	}{plain: (*plain)(r)}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var err error
	r.OpenCodeModel, r.OpenCodeProvider, err = ResolveModelSelection(r.OpenCodeModel, r.OpenCodeProvider, decoded.Model, decoded.Provider)
	return err
}

func (c *RunConfig) UnmarshalJSON(data []byte) error {
	type plain RunConfig
	decoded := struct {
		*plain
		Model    string `json:"model"`
		Provider string `json:"provider"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var err error
	c.OpenCodeModel, c.OpenCodeProvider, err = ResolveModelSelection(c.OpenCodeModel, c.OpenCodeProvider, decoded.Model, decoded.Provider)
	return err
}
