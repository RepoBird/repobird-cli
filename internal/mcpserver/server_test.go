// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

// tbdMCPSession exercises the SDK's newline-delimited transport and lifecycle.
func tbdMCPSession(t *testing.T, handler http.HandlerFunc) (*mcp.ClientSession, context.Context) {
	t.Helper()
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := New("tbd-test-key", httpServer.URL).Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "tbd-test-agent", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session, ctx
}

func tbdMCPCall(t *testing.T, session *mcp.ClientSession, ctx context.Context, name string, args map[string]any) map[string]any {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	require.False(t, result.IsError, "%v", result.Content)
	data, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Len(t, result.Content, 1)
	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	require.JSONEq(t, string(data), text.Text)
	return decoded
}

func TestTBDMCPToolsUseExistingAPIContract(t *testing.T) {
	t.Parallel()
	requests := make(chan map[string]any, 4)
	session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tbd-test-key" {
			t.Error("missing configured authorization")
		}
		switch r.URL.Path {
		case "/api/v1/runs":
			if r.Method != http.MethodPost {
				t.Errorf("method = %s", r.Method)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			body["headerIdempotencyKey"] = r.Header.Get("Idempotency-Key")
			requests <- body
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":123,"status":"QUEUED","createdAt":"2026-10-10T10:00:00Z"}}`))
		case "/api/v1/runs/123":
			_, _ = w.Write([]byte(`{"data":{"id":123,"publicId":"run_public","status":"DONE","repositoryName":"acme/webapp","prUrl":"https://example.test/pr/42","reasoningEffort":"future-adaptive"}}`))
		case "/api/v1/repositories":
			_, _ = w.Write([]byte(`{"data":[{"id":789,"name":"acme/webapp","repoOwner":"acme","repoName":"webapp","isEnabled":true,"defaultBranch":"main","githubInstallationId":17}]}`))
		case "/api/v1/runs/123/agent-logs":
			if r.URL.Query().Get("afterSeq") != "4" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			if r.Header.Get("Accept") != "application/x-ndjson" {
				t.Error("missing NDJSON accept header")
			}
			_, _ = w.Write([]byte("{\"id\":\"msg-5\",\"seq\":5,\"type\":\"assistant\",\"content\":\"Added tests\\nAll pass\",\"futureField\":{\"ok\":true}}\n\n{\"id\":\"msg-6\",\"seq\":6,\"type\":\"tool_call\",\"toolName\":\"go test\",\"toolParams\":\"./...\"}\n"))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	catalog, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	require.Len(t, catalog.Tools, 4)
	schemas := map[string]*mcp.Tool{}
	for _, tool := range catalog.Tools {
		schemas[tool.Name] = tool
		require.NotNil(t, tool.InputSchema)
		require.NotNil(t, tool.OutputSchema)
	}
	require.Contains(t, schemas, "create_run")
	require.Nil(t, schemas["create_run"].Annotations)
	for _, name := range []string{"get_status", "list_repos", "get_logs"} {
		require.True(t, schemas[name].Annotations.ReadOnlyHint)
	}
	schemaJSON, err := json.Marshal(schemas["create_run"].InputSchema)
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(schemaJSON, &schema))
	require.ElementsMatch(t, []any{"prompt", "repository"}, schema["required"])

	created := tbdMCPCall(t, session, ctx, "create_run", map[string]any{"prompt": "Add parser tests", "repository": "acme/webapp"})
	require.Equal(t, "123", created["id"])
	require.Equal(t, "QUEUED", created["status"])
	body := <-requests
	require.Equal(t, "acme/webapp", body["repositoryName"])
	require.Equal(t, "Add parser tests", body["prompt"])
	require.Equal(t, "opencode", body["agent"])
	require.Equal(t, "run", body["runType"])
	require.NotContains(t, body, "repository")
	require.NotContains(t, body, "opencodeModel")
	require.NotContains(t, body, "opencodeProvider")
	require.NotContains(t, body, "reasoningEffort")

	tbdMCPCall(t, session, ctx, "create_run", map[string]any{
		"prompt": "Add tests", "repository": "acme/webapp", "runType": "pro", "source": "main", "target": "agent/tests",
		"branchOnly": true, "outputBranchPolicy": "reuse", "opencodeModel": "future/model", "opencodeProvider": "future-provider",
		"reasoningEffort": "future-effort", "idempotencyKey": "tbd-submission", "title": "Tests", "context": "Parser coverage",
		"files": []string{"parser.go"}, "providerCredentialId": "cred_test", "providerMode": "byok-user",
		"gitlabCredential": map[string]any{"mode": "stored_token_reference", "tokenReferenceId": "glref_test"}, "acknowledgePromptRisk": true,
	})
	body = <-requests
	for key, expected := range map[string]any{
		"runType": "pro", "agent": "opencode", "baseBranch": "main", "outputMode": "branch", "outputBranch": "agent/tests",
		"outputBranchPolicy": "reuse", "opencodeModel": "future/model", "opencodeProvider": "future-provider", "reasoningEffort": "future-effort",
		"headerIdempotencyKey": "tbd-submission", "title": "Tests", "context": "Parser coverage", "providerCredentialId": "cred_test",
		"providerMode": "byok-user", "acknowledgePromptRisk": true,
	} {
		require.Equal(t, expected, body[key], key)
	}
	require.Equal(t, []any{"parser.go"}, body["files"])
	require.Equal(t, map[string]any{"mode": "stored_token_reference", "tokenReferenceId": "glref_test"}, body["gitlabCredential"])
	status := tbdMCPCall(t, session, ctx, "get_status", map[string]any{"run_id": "123"})
	require.Equal(t, "DONE", status["status"])
	require.Equal(t, "https://example.test/pr/42", status["prUrl"])
	require.Equal(t, "future-adaptive", status["reasoningEffort"])
	repos := tbdMCPCall(t, session, ctx, "list_repos", map[string]any{})
	require.Len(t, repos["repositories"], 1)
	require.Equal(t, "acme/webapp", repos["repositories"].([]any)[0].(map[string]any)["name"])
	logs := tbdMCPCall(t, session, ctx, "get_logs", map[string]any{"run_id": "123", "after_seq": 4})
	messages := logs["messages"].([]any)
	require.Len(t, messages, 2)
	require.Equal(t, float64(5), messages[0].(map[string]any)["seq"])
	require.Equal(t, map[string]any{"ok": true}, messages[0].(map[string]any)["futureField"])
	require.Equal(t, "Added tests\nAll pass", messages[0].(map[string]any)["content"])
}

func TestTBDMCPRejectsInvalidArgumentsWithoutHTTP(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	tests := []struct {
		name     string
		args     map[string]any
		protocol bool
	}{
		{"unknown_tool", map[string]any{}, true},
		{"create_run", map[string]any{"prompt": "task"}, false},
		{"create_run", map[string]any{"prompt": 42, "repository": "owner/repo"}, false},
		{"create_run", map[string]any{"prompt": "task", "repository": "owner/repo", "typo": true}, false},
		{"create_run", map[string]any{"prompt": " ", "repository": "owner/repo"}, false},
		{"create_run", map[string]any{"prompt": "task", "repository": " "}, false},
		{"create_run", map[string]any{"prompt": "task", "repository": "owner/repo", "runType": "bad"}, false},
		{"create_run", map[string]any{"prompt": "task", "repository": "owner/repo", "outputMode": "bad"}, false},
		{"create_run", map[string]any{"prompt": "task", "repository": "owner/repo", "outputBranchPolicy": "bad"}, false},
		{"get_status", map[string]any{}, false},
		{"get_status", map[string]any{"run_id": 123}, false},
		{"get_status", map[string]any{"run_id": " "}, false},
		{"get_logs", map[string]any{"run_id": "123", "after_seq": 1.5}, false},
		{"get_logs", map[string]any{"run_id": "123", "after_seq": -1}, false},
		{"get_logs", map[string]any{"run_id": ""}, false},
		{"list_repos", map[string]any{"unexpected": true}, false},
	}
	for _, tc := range tests {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if tc.protocol {
			require.Error(t, err, "%s %v", tc.name, tc.args)
		} else {
			require.NoError(t, err)
			require.True(t, result.IsError, "%s %v", tc.name, tc.args)
		}
	}
	require.Zero(t, calls.Load())
}

func TestTBDMCPAPIAndDecodeErrors(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"create_run", "get_status", "list_repos", "get_logs"} {
		for _, response := range []struct {
			name   string
			status int
			body   string
		}{
			{"unauthorized", 401, `{"error":"Invalid API key tbd-test-key"}`},
			{"not_found", 404, `{"error":"Run not found"}`},
			{"malformed", 200, `{broken`},
		} {
			t.Run(tool+"/"+response.name, func(t *testing.T) {
				t.Parallel()
				session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(response.status)
					_, _ = w.Write([]byte(response.body))
				})
				args := map[string]any{}
				if tool == "create_run" {
					args = map[string]any{"prompt": "task", "repository": "owner/repo"}
				}
				if tool == "get_status" || tool == "get_logs" {
					args = map[string]any{"run_id": "123"}
				}
				result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
				require.NoError(t, err)
				require.True(t, result.IsError)
				data, err := json.Marshal(result)
				require.NoError(t, err)
				require.NotContains(t, string(data), "tbd-test-key")
				require.Nil(t, result.StructuredContent)
				catalog, err := session.ListTools(ctx, nil)
				require.NoError(t, err)
				require.Len(t, catalog.Tools, 4)
			})
		}
	}
}

func TestTBDMCPEmptyArraysAndDirectRun(t *testing.T) {
	t.Parallel()
	session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/repositories":
			_, _ = w.Write([]byte(`{"data":[]}`))
		case "/api/v1/runs/123/agent-logs":
			if r.URL.RawQuery != "" {
				t.Errorf("unexpected query %s", r.URL.RawQuery)
			}
		default:
			_, _ = w.Write([]byte(`{"id":"123","status":"PROCESSING"}`))
		}
	})
	require.Equal(t, []any{}, tbdMCPCall(t, session, ctx, "list_repos", map[string]any{})["repositories"])
	require.Equal(t, []any{}, tbdMCPCall(t, session, ctx, "get_logs", map[string]any{"run_id": "123"})["messages"])
	require.Equal(t, "PROCESSING", tbdMCPCall(t, session, ctx, "get_status", map[string]any{"run_id": "123"})["status"])
}

func TestReviewRequiredMCPKeepsReadAccess(t *testing.T) {
	for _, code := range []string{"PROMPT_REVIEW_REQUIRED", "ACCOUNT_REVIEW_REQUIRED"} {
		t.Run(code, func(t *testing.T) {
			var posts atomic.Int32
			session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/api/v1/runs":
					posts.Add(1)
					w.WriteHeader(http.StatusForbidden)
					_, _ = fmt.Fprintf(w, `{"error":{"code":%q,"message":"private prompt","author":"private identity"}}`, code)
				case r.Method == http.MethodGet && r.URL.Path == "/api/v1/runs/123":
					_, _ = w.Write([]byte(`{"data":{"id":123,"status":"DONE"}}`))
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			})
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_run", Arguments: map[string]any{
				"prompt": "private prompt", "repository": "acme/webapp", "acknowledgePromptRisk": true,
			}})
			require.NoError(t, err)
			require.True(t, result.IsError)
			require.Len(t, result.Content, 1)
			message := result.Content[0].(*mcp.TextContent).Text
			require.Contains(t, message, code)
			require.Contains(t, message, "admin")
			require.NotContains(t, message, "private")
			status := tbdMCPCall(t, session, ctx, "get_status", map[string]any{"run_id": "123"})
			require.Equal(t, "DONE", status["status"])
			require.EqualValues(t, 1, posts.Load())
		})
	}
}

func TestTBDMCPDoesNotRetryCreation(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"Temporarily unavailable"}`))
	})
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_run", Arguments: map[string]any{"prompt": "task", "repository": "owner/repo"}})
	require.NoError(t, err)
	require.True(t, result.IsError)
	require.Equal(t, int32(1), calls.Load())
}

func TestTBDMCPCallCancellationReachesHTTP(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"create_run", "get_status", "list_repos", "get_logs"} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			started, cancelled := make(chan struct{}), make(chan struct{})
			session, ctx := tbdMCPSession(t, func(_ http.ResponseWriter, r *http.Request) {
				var body any
				if r.Method == http.MethodPost {
					_ = json.NewDecoder(r.Body).Decode(&body)
				}
				close(started)
				select {
				case <-r.Context().Done():
					close(cancelled)
				case <-time.After(5 * time.Second):
				}
			})
			args := map[string]any{}
			if tool == "create_run" {
				args = map[string]any{"prompt": "task", "repository": "owner/repo"}
			}
			if tool == "get_status" || tool == "get_logs" {
				args = map[string]any{"run_id": "123"}
			}
			callCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, err := session.CallTool(callCtx, &mcp.CallToolParams{Name: tool, Arguments: args})
				done <- err
			}()
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("HTTP call never started")
			}
			cancel()
			select {
			case err := <-done:
				require.Error(t, err)
			case <-ctx.Done():
				t.Fatal("tool call did not cancel")
			}
			select {
			case <-cancelled:
			case <-ctx.Done():
				t.Fatal("HTTP call did not cancel")
			}
		})
	}
}

func TestTBDMCPMissingRunIDIsToolFailure(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"create_run", "get_status"} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"data":{"status":"QUEUED"}}`))
			})
			args := map[string]any{"run_id": "123"}
			if tool == "create_run" {
				args = map[string]any{"prompt": "task", "repository": "owner/repo"}
			}
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
			require.NoError(t, err)
			require.True(t, result.IsError)
			require.Contains(t, result.Content[0].(*mcp.TextContent).Text, "no run ID")
		})
	}
}

func TestTBDMCPConcurrentReadCalls(t *testing.T) {
	t.Parallel()
	session, ctx := tbdMCPSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/repositories" {
			_, _ = w.Write([]byte(`{"data":[]}`))
		} else {
			_, _ = w.Write([]byte(`{"data":{"id":123,"status":"PROCESSING"}}`))
		}
	})
	results := make(chan error, 16)
	for i := 0; i < cap(results); i++ {
		go func() {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_status", Arguments: map[string]any{"run_id": "123"}})
			if err == nil && result.IsError {
				err = fmt.Errorf("get_status failed: %v", result.Content)
			}
			if err == nil {
				result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_repos", Arguments: map[string]any{}})
				if err == nil && result.IsError {
					err = fmt.Errorf("list_repos failed: %v", result.Content)
				}
			}
			results <- err
		}()
	}
	for i := 0; i < cap(results); i++ {
		select {
		case err := <-results:
			require.NoError(t, err)
		case <-ctx.Done():
			t.Fatal("concurrent tool calls did not finish")
		}
	}
}
