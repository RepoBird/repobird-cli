//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyMalformedYAMLPreventsExecution(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":123,"status":"QUEUED"}}`))
	}))
	defer server.Close()
	for _, environment := range []string{"prod", "development"} {
		for _, field := range []string{"model", "provider", "opencodeModel", "opencodeProvider"} {
			t.Run(environment+"/"+field, func(t *testing.T) {
				homeDir := SetupTestConfig(t)
				env := map[string]string{
					"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"),
					"XDG_CACHE_HOME": t.TempDir(), "REPOBIRD_API_URL": server.URL,
					"REPOBIRD_API_KEY": "TEST_KEY", "REPOBIRD_ENV": environment, "NO_COLOR": "true",
				}
				path := filepath.Join(t.TempDir(), "task.yaml")
				input := "repository: acme/webapp\nprompt: Fix auth\n" + field + ": [future/model]\n"
				require.NoError(t, os.WriteFile(path, []byte(input), 0o600))
				for _, preview := range []bool{true, false} {
					args := []string{"run", path, "--json", "--force", "--acknowledge-prompt-risk"}
					if preview {
						args = append(args, "--dry-run")
					}
					before := requests.Load()
					result := RunCommandWithEnv(t, env, args...)
					require.NotZero(t, result.ExitCode)
					require.Contains(t, result.Stderr, field+" must be a string")
					require.Empty(t, result.Stdout)
					require.Equal(t, before, requests.Load(), "invalid selection must fail before HTTP submission")
				}
			})
		}
	}
}

func TestModelSelection6JyMalformedMarkdownPreventsExecution(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":123,"status":"QUEUED"}}`))
	}))
	defer server.Close()
	for _, environment := range []string{"prod", "development"} {
		for _, field := range []string{"model", "provider", "opencodeModel", "opencodeProvider"} {
			for _, value := range []string{"42", "true", "null", "[future/model]", "{id: future/model}", ""} {
				t.Run(environment+"/"+field+"/"+value, func(t *testing.T) {
					homeDir := SetupTestConfig(t)
					env := map[string]string{
						"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"),
						"XDG_CACHE_HOME": t.TempDir(), "REPOBIRD_API_URL": server.URL,
						"REPOBIRD_API_KEY": "TEST_KEY", "REPOBIRD_ENV": environment, "NO_COLOR": "true",
					}
					path := filepath.Join(t.TempDir(), "task.md")
					input := "---\nrepository: acme/webapp\nprompt: Fix auth\n" + field + ": " + value + "\n---\nTask context."
					require.NoError(t, os.WriteFile(path, []byte(input), 0o600))
					for _, preview := range []bool{true, false} {
						args := []string{"run", path, "--json", "--force", "--acknowledge-prompt-risk"}
						if preview {
							args = append(args, "--dry-run")
						}
						before := requests.Load()
						result := RunCommandWithEnv(t, env, args...)
						require.NotZero(t, result.ExitCode)
						require.Contains(t, result.Stderr, field+" must be a string")
						require.Empty(t, result.Stdout)
						require.Equal(t, before, requests.Load(), "invalid frontmatter must fail before HTTP submission")
					}
				})
			}
		}
	}
}

func TestModelSelection6JyWireAndDevelopmentGate(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/v1/runs", r.URL.Path)
		require.Equal(t, "Bearer TEST_KEY", r.Header.Get("Authorization"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if body["opencodeModel"] == "rejected/model" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"MODEL_NOT_AVAILABLE","message":"Selected model unavailable"}`))
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":123,"status":"QUEUED","runType":"pro","model":"future/model-v99"}}`))
	}))
	defer server.Close()
	for _, environment := range []string{"prod", "dev", "development"} {
		for _, format := range []string{"flags", "json", "yaml", "md", "stdin"} {
			t.Run(environment+"/"+format, func(t *testing.T) {
				homeDir := SetupTestConfig(t)
				env := map[string]string{
					"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"),
					"XDG_CACHE_HOME": t.TempDir(), "REPOBIRD_API_URL": server.URL,
					"REPOBIRD_API_KEY": "TEST_KEY", "REPOBIRD_ENV": environment, "NO_COLOR": "true",
				}
				args := []string{"run", "--json", "--force", "--acknowledge-prompt-risk"}
				content := `{"repository":"acme/webapp","prompt":"Fix auth","model":"future/model-v99","provider":"future"}`
				if format == "flags" {
					args = append(args, "--repo", "acme/webapp", "--prompt", "Fix auth", "--model", "future/model-v99", "--provider", "future")
				} else if format != "stdin" {
					if format != "json" {
						content = "repository: acme/webapp\nprompt: Fix auth\nmodel: future/model-v99\nprovider: future\n"
						if format == "md" {
							content = "---\n" + content + "---\nTask context."
						}
					}
					path := filepath.Join(t.TempDir(), "task."+format)
					require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
					args = append(args, path)
				}
				for _, preview := range []bool{true, false} {
					invocation := append([]string(nil), args...)
					if preview {
						invocation = append(invocation, "--dry-run")
					}
					mu.Lock()
					before := len(bodies)
					mu.Unlock()
					var stdout, stderr string
					var exitCode int
					if format == "stdin" {
						cmd := exec.Command(BuildBinary(t), invocation...)
						cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
						for k, v := range env {
							cmd.Env = append(cmd.Env, k+"="+v)
						}
						cmd.Stdin = strings.NewReader(content)
						var out, errOut strings.Builder
						cmd.Stdout, cmd.Stderr = &out, &errOut
						err := cmd.Run()
						if err != nil {
							require.IsType(t, &exec.ExitError{}, err)
							exitCode = cmd.ProcessState.ExitCode()
						}
						stdout, stderr = out.String(), errOut.String()
					} else {
						result := RunCommandWithEnv(t, env, invocation...)
						stdout, stderr, exitCode = result.Stdout, result.Stderr, result.ExitCode
					}
					mu.Lock()
					after := len(bodies)
					mu.Unlock()
					if environment == "prod" {
						require.NotZero(t, exitCode)
						require.Contains(t, stderr, "model selection is development-only")
						require.Empty(t, stdout)
						require.Equal(t, before, after, "gate must prevent submission")
						continue
					}
					if preview {
						require.Equal(t, before, after, "dry-run must not submit")
					} else {
						require.Equal(t, before+1, after)
					}
					require.Zero(t, exitCode, stderr)
					var output struct {
						Request map[string]any `json:"request"`
					}
					require.NoError(t, json.Unmarshal([]byte(stdout), &output))
					require.Equal(t, "future/model-v99", output.Request["opencodeModel"])
					require.Equal(t, "future", output.Request["opencodeProvider"])
				}
			})
		}
	}
	mu.Lock()
	for _, body := range bodies {
		require.Equal(t, "future/model-v99", body["opencodeModel"])
		require.Equal(t, "future", body["opencodeProvider"])
		require.Equal(t, "opencode", body["agent"])
		require.NotContains(t, body, "model")
		require.NotContains(t, body, "provider")
	}
	before := len(bodies)
	mu.Unlock()
	homeDir := SetupTestConfig(t)
	rejected := RunCommandWithEnv(t, map[string]string{
		"HOME": homeDir, "XDG_CONFIG_HOME": filepath.Join(homeDir, ".config"),
		"REPOBIRD_ENV": "dev", "REPOBIRD_API_URL": server.URL, "REPOBIRD_API_KEY": "TEST_KEY",
	}, "run", "--repo", "acme/webapp", "--prompt", "Rejected selection", "--model", "rejected/model", "--force", "--acknowledge-prompt-risk")
	require.NotZero(t, rejected.ExitCode)
	require.Contains(t, rejected.Stderr, "MODEL_NOT_AVAILABLE")
	mu.Lock()
	defer mu.Unlock()
	require.Len(t, bodies, before+1, "server rejection must not cause a fallback request")
	require.Equal(t, "rejected/model", bodies[len(bodies)-1]["opencodeModel"])
	require.NotContains(t, bodies[len(bodies)-1], "opencodeProvider", "optional provider must remain omitted")
}
