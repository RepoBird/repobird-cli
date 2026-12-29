package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyConfigLoaderGate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task.yaml")
	require.NoError(t, os.WriteFile(path, []byte("repository: acme/webapp\nprompt: Fix auth\nmodel: future/model-v99\nprovider: future\n"), 0o600))
	for _, env := range []string{"", "prod", "production", "dev", "development"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv(EnvEnvironment, env)
			request, err := NewConfigLoader().LoadConfig(path)
			if env == "dev" || env == "development" {
				require.NoError(t, err)
				require.Equal(t, "future/model-v99", request.OpenCodeModel)
				require.Equal(t, "future", request.OpenCodeProvider)
			} else {
				require.ErrorContains(t, err, "model selection is development-only")
			}
		})
	}
}
