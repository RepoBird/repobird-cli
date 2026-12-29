// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestTBDMCPBinaryStdioAndDebugIsolation(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer tbd-binary-key" {
			t.Error("missing API key")
		}
		switch r.URL.Path {
		case "/api/v1/repositories":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Repository access denied"}`))
		case "/api/v1/runs":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["agent"] != "opencode" || body["repositoryName"] != "owner/repo" {
				t.Errorf("incorrect creation request: %v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":456,"status":"QUEUED"}}`))
		case "/api/v1/runs/456":
			_, _ = w.Write([]byte(`{"data":{"id":456,"status":"DONE"}}`))
		case "/api/v1/runs/456/agent-logs":
			_, _ = w.Write([]byte("{\"type\":\"assistant\",\"content\":\"Done\",\"seq\":1}\n"))
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	homeDir := t.TempDir()
	process := exec.CommandContext(ctx, BuildBinary(t), "mcp", "--debug")
	process.Env = []string{
		"HOME=" + homeDir, "XDG_CONFIG_HOME=" + filepath.Join(homeDir, ".config"),
		"REPOBIRD_API_KEY=tbd-binary-key", "REPOBIRD_API_URL=" + httpServer.URL,
		"REPOBIRD_DEBUG_LOG=1", "REPOBIRD_DEBUG_API_URL=1", "NO_COLOR=true",
	}
	var stderr bytes.Buffer
	process.Stderr = &stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "tbd-binary-agent", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: process}, nil)
	require.NoError(t, err)
	defer func() { _ = session.Close() }()
	catalog, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	require.Len(t, catalog.Tools, 4)
	for _, tc := range []struct {
		name    string
		args    map[string]any
		failure bool
	}{
		{"list_repos", map[string]any{}, true},
		{"create_run", map[string]any{"prompt": "Add tests", "repository": "owner/repo"}, false},
		{"get_status", map[string]any{"run_id": "456"}, false},
		{"get_logs", map[string]any{"run_id": "456"}, false},
	} {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.failure, result.IsError, tc.name)
		if !tc.failure {
			require.NotNil(t, result.StructuredContent)
		}
	}
	require.Equal(t, int32(4), calls.Load())
	// Closing the client's stdin must allow a clean exit, without terminating it.
	require.NoError(t, session.Close())
	require.NotNil(t, process.ProcessState)
	require.True(t, process.ProcessState.Success())
	require.NotContains(t, stderr.String(), "tbd-binary-key")
}

func TestTBDAgentDocsBinaryNeedsNoKeyOrNetwork(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	homeDir := t.TempDir()
	env := map[string]string{"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"), "REPOBIRD_API_KEY": "", "REPOBIRD_API_URL": server.URL}
	docs := RunCommandWithEnv(t, env, "docs", "--agents")
	AssertSuccess(t, docs)
	require.Contains(t, docs.Stdout, "# RepoBird tools for agents")
	require.Contains(t, docs.Stdout, "create_run")
	require.NotContains(t, docs.Stdout, "\x1b[")
	require.Empty(t, docs.Stderr)
	missingKey := RunCommandWithEnv(t, env, "mcp")
	require.NotZero(t, missingKey.ExitCode)
	require.Empty(t, missingKey.Stdout)
	require.Contains(t, missingKey.Stderr, "API key")
	require.Zero(t, calls.Load())
}
