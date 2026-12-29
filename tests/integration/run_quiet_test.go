// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepobirdhzVXLQuietShellContract(t *testing.T) {
	const validTask = `{"prompt":"Fix auth","repository":"acme/webapp"}`
	tests := []struct {
		name       string
		task       string
		args       []string
		createFail bool
		wantExit   int
		wantStdout string
		wantStderr string
		wantPosts  int32
	}{
		{name: "long flag with file", task: validTask, args: []string{"--quiet"}, wantStdout: "123\n", wantPosts: 1},
		{name: "short flag with file", task: validTask, args: []string{"-q"}, wantStdout: "123\n", wantPosts: 1},
		{name: "direct flags", args: []string{"-q", "-r", "acme/webapp", "-p", "Fix auth"}, wantStdout: "123\n", wantPosts: 1},
		{name: "preset flags", args: []string{"-q", "--basic", "-r", "acme/webapp", "-p", "Fix auth"}, wantStdout: "123\n", wantPosts: 1},
		{name: "auto-detected repository", task: `{"prompt":"Fix auth"}`, args: []string{"-q"}, wantStdout: "123\n", wantStderr: "Auto-detected repository: acme/webapp", wantPosts: 1},
		{name: "unknown field warning", task: `{"prompt":"Fix auth","repository":"acme/webapp","extra":true}`, args: []string{"-q"}, wantStdout: "123\n", wantStderr: "Ignoring unknown fields", wantPosts: 1},
		{name: "dry run", task: validTask, args: []string{"-q", "--dry-run"}},
		{name: "invalid input", task: `{"repository":"acme/webapp"}`, args: []string{"-q"}, wantExit: 1, wantStderr: "prompt"},
		{name: "invalid JSON", task: `{"prompt":`, args: []string{"-q"}, wantExit: 1, wantStderr: "Error:"},
		{name: "missing file", args: []string{"-q", "missing-task.json"}, wantExit: 1, wantStderr: "failed to read configuration file"},
		{name: "local JSON conflict", task: validTask, args: []string{"-q", "--json"}, wantExit: 1, wantStderr: "--quiet and --json cannot be used together"},
		{name: "follow conflict", task: validTask, args: []string{"-q", "--follow"}, wantExit: 1, wantStderr: "--quiet and --follow cannot be used together"},
		{name: "bulk input", task: `{"repository":"acme/webapp","runs":[{"prompt":"Fix auth"}]}`, args: []string{"-q"}, wantExit: 1, wantStderr: "--quiet requires a single run configuration"},
		{name: "server error", task: validTask, args: []string{"-q"}, createFail: true, wantExit: 3, wantStderr: "no runs remaining", wantPosts: 1},
		{name: "quiet wait failure", task: validTask, args: []string{"-q", "--wait"}, wantExit: 4, wantStdout: "123\n", wantStderr: "tests failed", wantPosts: 1},
		{name: "global JSON conflict", task: validTask, args: []string{"-q"}, wantExit: 1, wantStderr: "--quiet and --json cannot be used together"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var posts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/api/v1/runs":
					posts.Add(1)
					var request map[string]any
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Error(err)
						http.Error(w, "invalid request", http.StatusBadRequest)
						return
					}
					assert.Equal(t, "Fix auth", request["prompt"])
					assert.Equal(t, "acme/webapp", request["repositoryName"])
					if tt.createFail {
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"error":"NO_RUNS_REMAINING","message":"No credits remaining"}`))
						return
					}
					w.WriteHeader(http.StatusCreated)
					_, _ = w.Write([]byte(`{"data":{"id":123,"publicId":"run_public_123","status":"QUEUED","repositoryName":"acme/webapp"}}`))
				case r.Method == http.MethodGet && r.URL.Path == "/api/v1/runs/123":
					_, _ = w.Write([]byte(`{"data":{"id":123,"status":"FAILED","error":"tests failed"}}`))
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			homeDir := t.TempDir()
			env := map[string]string{
				"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"),
				"XDG_CACHE_HOME":   filepath.Join(homeDir, ".cache"),
				"REPOBIRD_API_URL": server.URL, "REPOBIRD_API_KEY": "TEST_KEY",
				"REPOBIRD_ENV": "prod", "NO_COLOR": "true",
				"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "remote.origin.url",
				"GIT_CONFIG_VALUE_0": "https://github.com/acme/webapp.git",
			}
			args := []string{"run"}
			if tt.name == "global JSON conflict" {
				args = []string{"--json", "run"}
			}
			if tt.task != "" {
				args = append(args, CreateTestFile(t, homeDir, "task.json", tt.task))
			}
			args = append(args, tt.args...)
			result := RunCommandWithEnv(t, env, args...)
			require.Equal(t, tt.wantExit, result.ExitCode, "stderr: %s", result.Stderr)
			require.Equal(t, tt.wantStdout, result.Stdout)
			if tt.wantStderr == "" {
				require.Empty(t, result.Stderr)
			} else {
				require.Contains(t, result.Stderr, tt.wantStderr)
			}
			require.Equal(t, tt.wantPosts, posts.Load())
		})
	}
}
