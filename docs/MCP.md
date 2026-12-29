# MCP server and agent usage

`repobird mcp` exposes the existing RepoBird API over MCP stdio for Claude Code,
Codex, OpenCode, and other MCP clients. It uses the normal RepoBird configuration:
`REPOBIRD_API_KEY` or a stored API key, `--config` for a custom config file, and
`REPOBIRD_API_URL` to override the API URL. It requires an API key before starting.

Configure your client's local stdio server with the executable `repobird` and
arguments `["mcp"]`. A typical MCP server entry is:

```json
{
  "mcpServers": {
    "repobird": {
      "command": "repobird",
      "args": ["mcp"]
    }
  }
}
```

Provide the API key through the client process environment or your existing
RepoBird configuration. Keep credentials out of committed client config files.
Use the client's format for registering local servers; the executable and
arguments above are the same for all clients.

| Tool | Arguments | Result |
| --- | --- | --- |
| `create_run` | Required `prompt`, `repository`; optional run configuration fields | Run object with `id` and `status` |
| `get_status` | Required string `run_id` | Current run object |
| `list_repos` | Empty object | Object containing a `repositories` array |
| `get_logs` | Required string `run_id`; optional integer `after_seq` ≥ 0 | Object containing a `messages` array |

For example, call `create_run` with
`{"prompt":"Add tests for the parser","repository":"owner/repo"}`. Creation
uses OpenCode and returns immediately. It consumes credits and can modify the
repository. Use the returned `id` with `get_status` and `get_logs`; logs return a
single snapshot rather than following a stream. Empty repository/log results
contain empty arrays. Log records retain API extension fields such as `seq`.

Creation accepts the CLI's optional `runType` (default `run`, also `basic`, `pro`,
and legacy `plan`), `title`, `context`, `files`, `baseBranch`, `outputMode`,
`outputBranch`, `prTargetBranch`, `outputBranchPolicy`, `opencodeModel`,
`opencodeProvider`, `reasoningEffort`, `providerCredentialId`, `providerMode`,
`gitlabCredential`, `acknowledgePromptRisk`, and `idempotencyKey`. Legacy `source`,
`target`, `branchOnly`, and `outputMode: "pr"` aliases use the same normalization
as the CLI. Omitted model, provider, and reasoning preferences leave policy to
the server; explicit opaque preferences pass through unchanged. Creation is not
automatically retried; reuse an `idempotencyKey` when retrying the same submission.

If `create_run` returns `isError: true` with `PROMPT_REVIEW_REQUIRED` (task)
or `ACCOUNT_REVIEW_REQUIRED` (account) in the text block, stop and wait for
admin review. Do not retry or set `acknowledgePromptRisk` to clear a hold.
You can still use `get_status`, `list_repos` and `get_logs` in the same session.

The server advertises JSON input/output schemas. Successful responses include
both `structuredContent` and a JSON text block for older clients. Invalid shapes
produce protocol errors, while API or semantic validation failures produce tool
results with `isError: true`. Tool cancellation propagates to HTTP requests.
The official MCP Go SDK handles initialization, version negotiation, notifications,
and stdio framing. Stdout contains protocol messages only; API debug logging is
disabled in this mode, including when `--debug` is supplied. Closing stdin ends
the server.

For a compact cheatsheet suitable for agent instructions, run
`repobird docs --agents`. It needs no authentication or network access and writes
plain Markdown to stdout. Existing `docs man`, `docs markdown`, and `docs yaml`
commands remain available.
