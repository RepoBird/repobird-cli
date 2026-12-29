# RepoBird CLI - API Reference

## Overview

REST API client implementation for RepoBird AI platform with resilience patterns and enterprise features.

For the live API contract, see the [REST API Reference](https://repobird.ai/docs/api-reference) or download the [public OpenAPI specification](https://api.repobird.ai/api/v1/openapi.yaml).

## Related Documentation
- **[Architecture Overview](ARCHITECTURE.md)** - System design and patterns
- **[Configuration Guide](CONFIGURATION-GUIDE.md)** - API key and environment setup
- **[Troubleshooting Guide](TROUBLESHOOTING.md)** - Debug mode and error handling
- **[Development Guide](DEVELOPMENT-GUIDE.md)** - Client usage examples

## Configuration

**Base URL:** `https://api.repobird.ai/api/v1`  
**OpenAPI spec:** `https://api.repobird.ai/api/v1/openapi.yaml`  
**REST API reference:** `https://repobird.ai/docs/api-reference`  
**Authentication:** Bearer token via `Authorization: Bearer <API_KEY>`  
**Timeout:** 45 minutes default  
**User Agent:** `repobird-cli/{version}`

## Core Endpoints

### Create Run
`POST /api/v1/runs` - Submit AI-powered code generation task

**Request:**
```json
{
  "prompt": "Fix authentication bug",
  "repositoryName": "org/repo",
  "baseBranch": "main",
  "outputMode": "pull_request",
  "outputBranch": "repobird/fix-authentication",
  "prTargetBranch": "release",
  "outputBranchPolicy": "create",
  "runType": "pro",
  "agent": "opencode",
  "opencodeModel": "openrouter/example-model",
  "opencodeProvider": "openrouter",
  "reasoningEffort": "max",
  "idempotencyKey": "task-2026-06-10-auth",
  "gitlabCredential": {
    "mode": "stored_token_reference",
    "tokenReferenceId": "glref_123"
  },
  "files": ["path/to/file"]
}
```

`sourceBranch`/`targetBranch`, `source`/`target`, and `branchOnly` remain legacy compatibility aliases. New create-run responses return canonical branch fields.
For direct API integrations, send `runType: "basic"` or `runType: "pro"` explicitly. CLI task files may still use `runType: "run"` for compatibility; the API currently normalizes unknown or CLI-style run types to Pro semantics.
For self-managed GitLab repositories, send a stored `gitlabCredential` reference as shown above. Managed GitLab.com repositories may omit it. Raw GitLab tokens and provider secrets are not accepted in CLI/API run creation payloads.

`reasoningEffort` is an optional, opaque preference. When supplied, the CLI
passes the string through unchanged. It does not maintain an allowed-value
catalog, choose a model or provider, select a default, determine eligibility, or
apply a fallback. The RepoBird service remains authoritative for validation and
the final run policy. The CLI exposes the field as `--reasoning-effort` and in
JSON/YAML task files.

`opencodeModel` and `opencodeProvider` are optional public selection fields. The
CLI forwards their values exactly as supplied, without a client-owned model
catalog, default substitution, or fallback. CLI arbitrary selection requires
`REPOBIRD_ENV=dev` or `development` and a development server; this client gate
does not define server eligibility. `--model`/`--provider` and the task-file
`model`/`provider` aliases map to these wire fields. The service remains
authoritative for model admission. Use `repobird models --json` to discover
public canonical IDs and providers.

When no preference is supplied, omit the field entirely:

```json
{
  "prompt": "Fix authentication bug",
  "repositoryName": "org/repo",
  "runType": "pro",
  "agent": "opencode"
}
```

The CLI also sends a non-empty `idempotencyKey` as the `Idempotency-Key` header. Current CLI builds protect retries locally by blocking identical repository, prompt, and run type submissions for 30 seconds unless `--force` is passed.

**Create Response:**
```json
{
  "data": {
    "id": 12345,
    "publicId": "run_123e4567-e89b-12d3-a456-426614174000",
    "status": "QUEUED",
    "message": "Run created successfully",
    "baseBranch": "main",
    "outputMode": "pull_request",
    "outputBranch": "repobird/fix-authentication",
    "prTargetBranch": "release",
    "outputBranchPolicy": "create"
  }
}
```

**Methods:**
```go
func (c *Client) CreateRun(ctx context.Context, req *RunRequest) (*Run, error)
func (c *Client) CreateRunWithRetry(ctx context.Context, req *RunRequest) (*Run, error)
```

### Get Run Status
`GET /api/v1/runs/{id}` - Retrieve run details and progress

**Response:**
```json
{
  "id": "run-123",
  "status": "pending|running|completed|failed|cancelled",
  "progress": { "percentage": 75, "message": "Processing..." },
  "model": "service-selected-model",
  "reasoningEffort": "service-selected-effort",
  "prUrl": "https://github.com/org/repo/pull/123"
}
```

`model` and `reasoningEffort` are optional response fields containing the policy
selected by the service. Older responses may use `opencodeModel`; the CLI
decodes that legacy alias into the canonical `model` field. The CLI displays
unfamiliar values as returned rather than validating them against a client-owned
catalog. Either field may be absent in legacy or partial responses, and its
absence does not cause the CLI to invent a value.

**Methods:**
```go
func (c *Client) GetRun(ctx context.Context, id string) (*Run, error)
func (c *Client) GetRunWithRetry(ctx context.Context, id string) (*Run, error)
```

### List Runs
`GET /api/v1/runs` - List user's runs with pagination

**Query Parameters:** `page`, `limit` (max 1000), `status`, `repository`

**Method:**
```go
func (c *Client) ListRuns(ctx context.Context, opts ListOptions) (*RunList, error)
```

### Additional Endpoints
- `GET /api/v1/models` - Anonymous-compatible public model catalog for discovery. The response contains only public descriptors, a catalog revision, capabilities, and default markers. The CLI preserves safe additive fields, omits internal policy data, and supports ETag/304 revalidation.
- `DELETE /api/v1/runs/{id}` - Cancel active run
- `GET /api/v1/runs/{id}/agent-logs` - Stream API-key-authenticated agent logs as NDJSON, with optional `afterSeq` polling.
- `GET /api/v1/user` - Get user info and credit balance
- `GET /api/v1/repositories` - List accessible repositories
- `GET /api/repos/{id}` - Get repository details, including branch defaults when enabled
- `PUT /api/repos/{id}` - Set or clear repository branch defaults when the repository-branch-defaults feature is enabled

## Error Handling

### Error Types
| Code | HTTP Status | Description | Retryable |
|------|-------------|-------------|-----------|
| `AUTH_FAILED` | 401 | Invalid API key | No |
| `NO_RUNS_REMAINING` | 403 | No credits available | No |
| `RATE_LIMITED` | 429 | Too many requests | Yes |
| `SERVER_ERROR` | 500 | Internal error | Yes |
| `SERVICE_UNAVAILABLE` | 503 | Service down | Yes |

### Error Response Format
```json
{
  "error": {
    "code": "AUTH_FAILED",
    "message": "Invalid API key",
    "retryable": false
  }
}
```

### Go Error Handling
```go
if err != nil {
    switch {
    case errors.IsAuthError(err):
        // Handle authentication error
    case errors.IsQuotaExceeded(err):
        // Handle quota error  
    case errors.IsRetryable(err):
        // Retry with exponential backoff
    }
}
```

## Resilience Patterns

### Retry Configuration
```go
type RetryConfig struct {
    MaxRetries     int           // Default: 5
    InitialDelay   time.Duration // Default: 1s
    MaxDelay       time.Duration // Default: 30s
    Multiplier     float64       // Default: 2.0
}
```

### Circuit Breaker
- **Failure Threshold:** 5 consecutive failures
- **Recovery Timeout:** 30 seconds
- **States:** Closed → Open → Half-Open → Closed

### Rate Limiting
**Client-side:** 10 req/s with burst of 20  
**Server-side:** 60 req/min, 1000 req/hour

**Response Headers:**
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 45
X-RateLimit-Reset: 1704067200
```

## Polling Operations

### Configuration
```go
poller := utils.NewPoller(PollerConfig{
    InitialInterval: 2 * time.Second,
    MaxInterval:     30 * time.Second,
    Timeout:         45 * time.Minute,
})
```

### Usage
```go
err := poller.Poll(ctx, func() (bool, error) {
    run, _ := client.GetRun(ctx, runID)
    return run.IsTerminal(), nil
})
```

## Client Usage

### Initialization
```go
// Simple
client := api.NewClient("<your-api-key>")

// With custom config
client := api.NewClient(api.Config{
    APIKey:  "<your-api-key>",
    BaseURL: "https://custom.api.url",
    Timeout: 30 * time.Second,
})
```

### Environment Variables
```bash
REPOBIRD_API_KEY=<your-api-key>
REPOBIRD_API_URL=https://custom.url  # Optional
REPOBIRD_DEBUG=true                  # Enable debug logging
```

### Example: Create and Poll Run
```go
// Create run
run, err := client.CreateRunWithRetry(ctx, &api.RunRequest{
    Prompt:       "Fix authentication bug",
    Repository:   "org/repo",
    BaseBranch:   "main",
    OutputMode:   "pull_request",
    RunType:      "pro",
})

// Poll for completion
poller := utils.NewPoller(config)
err = poller.Poll(ctx, func() (bool, error) {
    run, err := client.GetRun(ctx, run.ID)
    fmt.Printf("Status: %s (%.0f%%)\n", run.Status, run.Progress.Percentage)
    return run.IsTerminal(), err
})
```

## Performance

### Connection Pooling
```go
transport := &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}
```

### Optimization Tips
- Use pagination for large datasets
- Enable HTTP/2 for multiplexing
- Implement response caching
- Monitor retry rates and circuit breaker state

## Debug Mode

Enable verbose logging:
```bash
REPOBIRD_DEBUG_LOG=1 repobird status
# Logs written to /tmp/repobird_debug.log
```

See **[Troubleshooting Guide](TROUBLESHOOTING.md)** for debugging techniques.
