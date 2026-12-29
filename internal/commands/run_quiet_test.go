// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/repobird/repobird-cli/internal/models"
)

func TestRepobirdhzVXLQuietSingleRun(t *testing.T) {
	tests := []struct {
		name       string
		runType    string
		dry        bool
		wait       bool
		status     string
		createFail bool
		wantOutput string
		wantCode   int
	}{
		{name: "create", runType: "run", wantOutput: "123\n"},
		{name: "preset selection stays silent", runType: "basic", wantOutput: "123\n"},
		{name: "dry run stays silent", runType: "run", dry: true},
		{name: "wait success", runType: "run", wait: true, status: "DONE", wantOutput: "123\n"},
		{name: "wait failure", runType: "run", wait: true, status: "FAILED", wantOutput: "123\n", wantCode: ExitCodeRunFailed},
		{name: "wait timeout", runType: "run", wait: true, status: "PROCESSING", wantOutput: "123\n", wantCode: ExitCodeTimeout},
		{name: "create failure", runType: "run", createFail: true, wantCode: ExitCodeQuota},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("REPOBIRD_API_URL", "")
			t.Setenv("REPOBIRD_ENV", "prod")
			t.Setenv("REPOBIRD_DEBUG_LOG", "")
			var posts, gets atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/api/v1/runs":
					posts.Add(1)
					var request map[string]any
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Error(err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					assert.Equal(t, "Fix auth", request["prompt"])
					assert.Equal(t, "acme/webapp", request["repositoryName"])
					assert.Equal(t, tt.runType, request["runType"])
					if tt.createFail {
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"error":"NO_RUNS_REMAINING","message":"No credits remaining"}`))
						return
					}
					w.WriteHeader(http.StatusCreated)
					_, _ = w.Write([]byte(`{"data":{"id":123,"publicId":"run_public_123","status":"QUEUED","repositoryName":"acme/webapp"}}`))
				case r.Method == http.MethodGet && r.URL.Path == "/api/v1/runs/123":
					gets.Add(1)
					_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
						"id": 123, "status": tt.status, "error": "tests failed",
					}})
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			restore := configureRunWaitTest(t, server.URL)
			defer restore()
			originalQuiet := quietRun
			quietRun = true
			defer func() { quietRun = originalQuiet }()
			jsonOutput = false
			dryRun = tt.dry
			wait = tt.wait
			if tt.wantCode == ExitCodeTimeout {
				waitTimeout = 20 * time.Millisecond
			}

			var runErr error
			output := captureRunStdout(t, func() {
				runErr = processSingleRun(&models.RunConfig{
					Prompt: "Fix auth", Repository: "acme/webapp", RunType: tt.runType,
				}, "")
			})
			require.Equal(t, tt.wantOutput, output)
			require.Equal(t, tt.wantCode, exitCodeForError(runErr))
			if tt.wantCode == ExitCodeSuccess {
				require.NoError(t, runErr)
			} else {
				require.Error(t, runErr)
			}
			if tt.dry {
				require.Zero(t, posts.Load())
			} else {
				require.EqualValues(t, 1, posts.Load())
			}
			if tt.wait {
				require.Positive(t, gets.Load())
			} else {
				require.Zero(t, gets.Load())
			}
		})
	}
}
