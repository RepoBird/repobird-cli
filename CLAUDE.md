# CLAUDE.md - RepoBird CLI Project Guidelines

## Project Overview
RepoBird CLI is a Go-based command-line tool for interacting with the RepoBird AI platform. It enables users to submit AI-powered code generation tasks, track their progress, and manage runs through both CLI commands and a rich Terminal User Interface.

## Current Migration Context
- RepoBird is in a large `repobird-next` migration from Claude-oriented workflows to OpenCode-oriented workflows.
- Product behavior should reflect credits-based runs. Do not model usage, quotas, pricing, or run availability around Basic/Pro run-count amounts unless the current product/API contract explicitly requires it for compatibility.

## Documentation
Core documentation is in the `docs/` directory:
- **[Architecture Overview](docs/ARCHITECTURE.md)** - System design and components
- **[API Reference](docs/API-REFERENCE.md)** - REST endpoints and client
- **[TUI Guide](docs/TUI-GUIDE.md)** - Terminal UI implementation
- **[Keymap Architecture](docs/KEYMAP-ARCHITECTURE.md)** - Key handling system
- **[Development Guide](docs/DEVELOPMENT-GUIDE.md)** - Setup and contributing
- **[Testing Guide](docs/TESTING-GUIDE.md)** - Testing strategies
- **[Configuration Guide](docs/CONFIGURATION-GUIDE.md)** - Settings and auth
- **[Troubleshooting Guide](docs/TROUBLESHOOTING.md)** - Common issues
- **[Bulk Runs Guide](docs/BULK-RUNS.md)** - Batch operations
- **[Dashboard Layouts](docs/DASHBOARD-LAYOUTS.md)** - Miller columns UI

## Quick Reference

### Core Technologies
- **Go 1.20+** with standard library preferred
- **Cobra** for CLI commands
- **Bubble Tea** for TUI with message-based navigation
- **Lipgloss** for terminal styling

### Project Structure
```
/cmd/repobird/      # Entry point
/internal/          # Private packages
  /api/             # API client
  /commands/        # CLI commands
  /tui/             # Terminal UI
    /views/         # TUI views
    /components/    # Shared components
    /cache/         # Caching layer
    /keymap/        # Key handling
  /config/          # Configuration
  /errors/          # Error handling
/pkg/               # Public packages
/docs/              # Documentation
```

## Development Guidelines

### Code Style
- Follow Go conventions and idioms
- Keep functions small (<50 lines)
- Explicit error handling
- No global state in runtime code
- Table-driven tests

### Critical Architecture Knowledge

#### Core Entry Points
- `cmd/repobird/main.go` - Application entry
- `internal/commands/root.go` - CLI command tree
- `internal/tui/app.go` - TUI router and navigation
- `internal/api/client.go` - API client implementation

#### Message-Based Navigation (TUI)
```go
// Never: view := NewDetailsView(...)
// Always: return v, func() tea.Msg { return NavigateToDetailsMsg{} }
```
App router (`internal/tui/app.go`) handles all view transitions.

#### View Constructor Pattern
```go
NewView(client, cache, id)  // Max 3 params, self-loading in Init()
```

#### Cache System
- `internal/tui/cache/simple_cache.go` - Main cache interface
- `internal/tui/cache/hybrid_cache.go` - Routing layer
- Terminal runs persist to disk, active runs in memory (5min TTL)
- Location: `~/.config/repobird/cache/users/{hash}/`

#### WindowLayout Critical Pattern
```go
// In view struct - start nil
layout *components.WindowLayout

// In Update() on WindowSizeMsg only
if v.layout == nil {
    v.layout = components.NewWindowLayout(width, height)
}
```
Never initialize in constructor - causes width issues.

#### Lipgloss Border Calculations (CRITICAL)
**Borders add 2 chars to width** - always subtract when calculating:
```go
// WRONG: Causes right-side cutoff
leftBox := lipgloss.NewStyle().Width(termWidth/2).Border(...)
rightBox := lipgloss.NewStyle().Width(termWidth/2).Border(...)

// CORRECT: Account for border expansion
totalWidth := termWidth - 4  // 2 boxes * 2 border chars
leftBox := lipgloss.NewStyle().Width(totalWidth/2).Border(...)
rightBox := lipgloss.NewStyle().Width(totalWidth/2).Border(...)
```

**Height calculations for full-screen views:**
```go
// Standard view with status bar
availableHeight := height - 1  // 1 for status

// With title and status
availableHeight := height - 3  // 2 for title, 1 for status

// Fix top border cutoff
availableHeight := height - 3  // Extra space
content := lipgloss.NewStyle().MarginTop(1).Render(boxes)
```

#### Key Processing Flow
`internal/tui/app.go::processKeyWithFiltering()` → Check disabled → Custom handler → Navigation → View Update

#### Dashboard Miller Columns Layout
Three-column hierarchical navigation (Repositories → Runs → Details):
```
│ Repositories │ Runs        │ Details     │
│ > myorg/app │ ✓ Fix bug   │ Run: 123    │
│   team/api  │ ⚡ Running   │ Status: ... │
```
- **Navigation**: Tab (forward), Shift+Tab/h (back), Enter (select)
- **Column widths**: 30%/35%/35% (standard), adjusts for terminal size
- **Status icons**: ✓ done, ⚡ running, ✗ failed, ○ pending
- **FZF search**: Press 'f' on any column for fuzzy filter

#### Dashboard File Split
Large views split for maintainability:
- `dashboard.go` - Core Bubble Tea methods
- `dash_navigation.go` - Key handling and column movement
- `dash_rendering.go` - Miller columns layout rendering
- `dash_data.go` - Data operations
- Pattern: `{view}_*.go` for large views

#### Error Handling
- `internal/errors/types.go` - Error types and classification
- Always use `errors.FormatUserError()` for CLI output
- `IsRetryable()`, `IsAuthError()` for error type checking

#### URL Management
- `internal/config/urls.go` - Centralized RepoBird URLs
- `internal/utils/url.go::GetAPIURL()` - API URL resolution
- **API URL Priority Order:**
  1. `REPOBIRD_API_URL` environment variable (highest priority)
  2. `REPOBIRD_ENV=dev` → `http://localhost:3000`
  3. Config file URL (from `~/.config/repobird/config.yaml`; legacy `~/.repobird/config.yaml` is still read)
4. Default production API → `https://api.repobird.ai`
- Dev mode automatically uses `localhost:3000` unless overridden
- Pricing URL shown for quota errors

#### Testing Patterns
- Mock API: `internal/api/mock_client.go`
- Cache isolation: `t.Setenv("XDG_CONFIG_HOME", tmpDir)`
- Navigation test: Check message types, not view instances

## Common Commands

### Development
```bash
make build          # Build binary
make test           # Run tests
make coverage       # Test coverage
make lint-fix       # Fix linting
make fmt            # Format code
make check          # Run all checks
```

### CLI Usage
```bash
repobird config set api-key YOUR_KEY
repobird models --json
repobird run task.json --follow
repobird tui
repobird bulk config.json
```

### Run Configuration Formats
The `repobird run` command supports multiple formats for task definitions:
- **JSON/YAML** - Single or bulk runs with `prompt` (required) and `repository` (required)
- **Markdown** - YAML frontmatter with documentation in body
- **JSONL** - JSON Lines for bulk operations
- **Stdin** - Pipe JSON directly

**Minimal single run**: `{"prompt": "task description", "repository": "owner/repo"}`

**Optional fields**: `target` (branch), `title`, `source` (base branch), `runType` (run|plan), `context`, `files`, `model`/`opencodeModel`, `provider`/`opencodeProvider`, `reasoningEffort`

Model discovery and admission are server-authoritative. `repobird models`
fetches the public catalog. Explicit `--model`/`--provider` values (including
legacy `--opencode-*` flags and task-file aliases) require `REPOBIRD_ENV=dev` or
`development` and are passed through unchanged as `opencodeModel`/`opencodeProvider`.
Basic and Pro runs omit client-owned model defaults.

**Bulk runs**: Top-level `repository` + `runs` array, each with its own `prompt`

See [Run Config Formats](docs/RUN-CONFIG-FORMATS.md) for complete examples.

## Testing Requirements
- **All changes must have comprehensive unit tests** - aim for full coverage
- Minimum 70% coverage for new code, target 100% where feasible
- Use table-driven tests for exhaustive scenario coverage
- Mock external dependencies
- Use `XDG_CONFIG_HOME` for test isolation
- Test both success and error paths
- Include edge cases and boundary conditions
See [Testing Guide](docs/TESTING-GUIDE.md) for patterns.

## Configuration
- API key via environment (`REPOBIRD_API_KEY`) or config
- Debug logging: `REPOBIRD_DEBUG_LOG=1`
- Cache location: `~/.config/repobird/cache/`
See [Configuration Guide](docs/CONFIGURATION-GUIDE.md) for details.

## Known Limitations
- Maximum 45-minute timeout for operations
- Dashboard loads up to 1000 runs
- No offline mode currently
- GitHub/GitLab repositories only

## AI Assistant Instructions

When working on this codebase:

### Development Rules
1. **Maintain backward compatibility** for CLI commands
2. **Follow established patterns** - study existing code first
3. **Write comprehensive tests** for all changes - aim for full coverage
4. **Use message-based navigation** in TUI - never create views directly
5. **Prefer editing existing files** over creating new ones
6. **Handle errors explicitly** with user-friendly messages
7. **Never log sensitive data** (API keys, tokens)

### Development Workflow
1. Read existing code before making changes
2. Follow Go idioms and project conventions
3. Test with `make check` before finalizing
4. Update relevant docs/ files for significant changes
5. Use `debug.LogToFilef()` for debugging TUI issues

### Testing Requirements for Todo Lists
When making changes to Go application code:
- **Always add `make test` as the final todo item** when modifying any `.go` files
- **Additionally add `make test-integration`** if CLI commands in `internal/commands/` are changed
- This ensures all code changes are validated before completion

### Critical Implementation Files
- **API Client**: `internal/api/client.go`, `internal/api/models.go`
- **TUI Router**: `internal/tui/app.go` (all navigation goes through here)
- **Cache**: `internal/tui/cache/simple_cache.go` (main interface)
- **Components**: `internal/tui/components/` (reusable UI elements)
- **Config**: `internal/config/manager.go` (settings management)
- **URLs**: `internal/config/urls.go` (dynamic URL management)
- **Retry Logic**: `internal/retry/retry.go` (exponential backoff)

### When Debugging
```bash
# Enable debug logging
REPOBIRD_DEBUG_LOG=1 repobird tui
tail -f /tmp/repobird_debug.log

# Check specific patterns
grep "CACHE\|NAV\|KEY" /tmp/repobird_debug.log
```

## Current Branch Context
Working on branch: `code-smells`
Main branch: `main`

## Branch And Remote Policy
- GitLab (`glab`) owns normal development branches, including `dev`.
- GitHub (`gh`) is release-facing only: keep only `main` and release tags there.
- Never push `dev` or `develop` to GitHub. If either branch exists on the GitHub remote, delete only that GitHub remote branch and leave GitLab untouched.
- GitHub Actions push triggers should target `main` only unless a release tag workflow explicitly requires tags.
- Before creating or pushing a release tag, verify the latest `main` GitHub CI gates are green. Do not publish a release from an unvalidated `main`.

## Final Checklist for Significant Changes
When completing major features:
1. ☐ Update relevant docs/ files if patterns changed
2. ☐ Run `make lint-fix fmt` to clean up code
3. ☐ Run `make test` to ensure tests pass
4. ☐ Update this file only if critical patterns changed
