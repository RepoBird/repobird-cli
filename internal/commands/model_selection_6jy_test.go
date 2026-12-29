package commands

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/repobird/repobird-cli/internal/config"
	"github.com/repobird/repobird-cli/internal/models"
	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyFlagConflicts(t *testing.T) {
	for _, args := range [][]string{
		{"--model", "one", "--opencode-model", "two"},
		{"--provider", "one", "--opencode-provider", "two"},
	} {
		cmd := newRunPresetCommand("basic")
		var output bytes.Buffer
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SetArgs(append([]string{"Fix auth"}, args...))
		require.ErrorContains(t, cmd.Execute(), "none of the others can be")
	}
	t.Cleanup(resetReasoningEffortRunFlags)
}

func TestModelSelection6JyModelsListErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"MODEL_CATALOG_UNAVAILABLE","message":"Catalog unavailable"}`))
	}))
	defer server.Close()
	previousConfig := cfg
	cfg = &config.SecureConfig{Config: &config.Config{APIURL: server.URL}}
	t.Setenv("REPOBIRD_API_URL", server.URL)
	t.Cleanup(func() { cfg = previousConfig; jsonOutput = false })
	for _, args := range [][]string{{"list"}, {"list", "--json"}} {
		cmd := newModelsCommand()
		var output bytes.Buffer
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SetArgs(args)
		require.ErrorContains(t, cmd.Execute(), "MODEL_CATALOG_UNAVAILABLE")
		require.NotContains(t, output.String(), "future/model")
	}
}

func TestModelSelection6JyFlagsAndFileOverrides(t *testing.T) {
	t.Setenv("REPOBIRD_ENV", "development")
	previousConfig := cfg
	cfg = &config.SecureConfig{Config: &config.Config{APIKey: "fake-local-key"}}
	t.Cleanup(func() { cfg = previousConfig; resetReasoningEffortRunFlags() })
	path := filepath.Join(t.TempDir(), "task.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"repository":"acme/webapp","prompt":"Fix auth","model":"file/model","provider":"file-provider"}`), 0o600))
	for _, name := range []string{"run", "basic", "pro"} {
		t.Run(name, func(t *testing.T) {
			resetReasoningEffortRunFlags()
			cmd := runCmd
			if name != "run" {
				cmd = newRunPresetCommand(name)
			}
			require.NoError(t, cmd.ParseFlags([]string{"--model", "future/model-v99", "--provider", "future", "--dry-run", "--json"}))
			if name != "run" {
				repo = "acme/webapp"
			}
			var runErr error
			output := captureRunStdout(t, func() {
				if name == "run" {
					runErr = runCommand(cmd, []string{path})
				} else {
					runErr = runCommandWithPreset(cmd, []string{"Fix auth"}, name)
				}
			})
			require.NoError(t, runErr)
			var result struct {
				Request map[string]any `json:"request"`
			}
			require.NoError(t, json.Unmarshal([]byte(output), &result))
			require.Equal(t, "future/model-v99", result.Request["opencodeModel"])
			require.Equal(t, "future", result.Request["opencodeProvider"])
			require.NotContains(t, result.Request, "model")
			require.NotContains(t, result.Request, "provider")
		})
	}
}

func TestModelSelection6JyProductionGate(t *testing.T) {
	t.Setenv("REPOBIRD_ENV", "prod")
	for _, selection := range []*models.RunConfig{
		{OpenCodeModel: "future/model"}, {OpenCodeProvider: "future"},
	} {
		for _, preview := range []bool{true, false} {
			dryRun = preview
			require.ErrorContains(t, processSingleRun(selection, ""), "model selection is development-only")
		}
	}
	t.Cleanup(func() { dryRun = false })
}
