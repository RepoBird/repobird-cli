# RepoBird CLI

<img width="1254" height="726" alt="cli-logo-loading" src="https://github.com/user-attachments/assets/12e06a97-161f-4286-a241-6060fd8d9f2c" />


[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](LICENSE)
[![CI Status](https://img.shields.io/github/actions/workflow/status/repobird/repobird-cli/ci.yml?branch=main)](https://github.com/repobird/repobird-cli/actions)
[![Release](https://img.shields.io/github/v/release/repobird/repobird-cli)](https://github.com/repobird/repobird-cli/releases)

**One-shot issue to PR with OpenCode-powered cloud agents**

RepoBird CLI is the command-line interface for [RepoBird.ai](https://repobird.ai) - OpenCode-powered cloud coding agents that handle everything from issue to PR. No chat loop, no local workstation babysitting, no manual Git operations. Write the task once, track the run, and review the PR when it is ready.

## 🎯 What is RepoBird?

RepoBird provides one-shot coding agents with complete Git automation. Unlike chat-based AI tools that require back-and-forth iterations and manual Git operations, RepoBird is simple: **issue in, PR out**.

Write your issue description once, and autonomous OpenCode-based agents handle the workflow: repository setup, implementation, testing, commits, and PR creation. Credits are the customer-facing unit for cloud agent work, so RepoBird no longer models availability around fixed Basic/Pro monthly run counts.

### Key Features

- 🚀 **One-Shot Execution**: No chat, no iterations - write once, ship automatically
- 🔧 **Complete Git Automation**: Never touch Git - perfect commits, branches, and PRs every time
- ⚡ **OpenCode Cloud Execution**: Launch OpenCode-backed coding agents without tying up your local machine
- 🤖 **Autonomous Agents**: Full cycle from repository setup to PR without human intervention
- 📊 **Real-Time Monitoring**: Track progress of all parallel runs in the TUI dashboard
- 🔒 **Isolated VM Execution**: Each agent runs in its own secure Debian microVM with full development tools
- 💳 **Credit-Based Usage**: Runs consume credits based on cloud agent work instead of fixed Basic/Pro run limits
- 🌐 **Complete Dev Environment**: Multi-language support, package managers, databases - everything needed to build real software
- 🤖 **AI Agent Skill**: `.skills/default/SKILL.md` teaches coding agents how to install, configure, and use RepoBird CLI

## 🎯 Why RepoBird?

### The Problem with Other AI Tools
- **IDE-based tools**: Run locally with resource constraints, handle one task at a time, require IDE context switching and manual Git operations
- **Other AI Agents**: Chat interfaces requiring multiple iterations, manual PR creation, no parallel execution capabilities, lack native GitHub integration

### The RepoBird Difference
**GitHub-Native Integration**: Lives entirely within your GitHub workflow as a GitHub App. Complete automation from issue to PR - no external tools, no context switching.

**Cloud-Based Execution**: Launch coding agents in managed cloud environments with full resources and no local constraints.

**One-Shot Simplicity**: Write your issue once, get a production-ready PR back. No chat, no iterations, no manual steps. 73% of PRs merge without changes.

**Complete Git Automation**: Our agents handle everything - branching, atomic commits with proper messages, comprehensive PR descriptions. You never touch Git.

**Enterprise-Grade Environment**: Each agent runs in an isolated cloud VM with full development tools, package managers, and internet access. RepoBird's forward-looking agent workflow is OpenCode-based.

**Credit-Based Runs**: Credits cover cloud agent work across model usage, orchestration, runtime, logs, and storage. Basic and Pro language may still appear as capability or model-selection presets in some API responses, but it should not be interpreted as fixed monthly run-count availability.

## 📦 Installation

### Quick Install (Linux/macOS)

```bash
curl -fsSL https://repobird.ai/install.sh | sh
```

Windows PowerShell:

```powershell
iwr -useb https://repobird.ai/install.ps1 | iex
```

### Direct Download

#### macOS
```bash
# Apple Silicon
curl -L https://github.com/RepoBird/repobird-cli/releases/latest/download/repobird-cli_darwin_arm64.tar.gz | tar xz && \
sudo mv repobird /usr/local/bin/

# Intel
curl -L https://github.com/RepoBird/repobird-cli/releases/latest/download/repobird-cli_darwin_amd64.tar.gz | tar xz && \
sudo mv repobird /usr/local/bin/
```

#### Linux
```bash
curl -L https://github.com/RepoBird/repobird-cli/releases/latest/download/repobird-cli_linux_amd64.tar.gz | tar xz && \
sudo mv repobird /usr/local/bin/
```

#### Windows
Download `repobird-cli_windows_amd64.zip` from the [latest release](https://github.com/RepoBird/repobird-cli/releases/latest) and extract `repobird.exe`.

### Build from Source

```bash
# Requires Go 1.25+
git clone https://github.com/RepoBird/repobird-cli.git
cd repobird-cli
make build
sudo cp build/repobird /usr/local/bin/
```

## 🚀 Quick Start

### 1. Install the Agent Skill

Install the default skill so your coding agent knows how to use RepoBird CLI:

```bash
npx skills add RepoBird/repobird-cli
```

Then ask your agent to use the `repobird-cli` skill when you want it to submit,
monitor, troubleshoot, or integrate RepoBird runs from your terminal, CI, hooks,
or direct API automation.

### 2. Get Your API Key

Sign up for a free account at [RepoBird.ai](https://repobird.ai) and get your API key from [Dashboard → API Keys](https://repobird.ai/dashboard/user-profile/api-keys).

### 3. Authenticate

```bash
# One-time setup
repobird login
# Enter your API key when prompted
```

### 4. Submit Your First Task (One-Shot)

```bash
# Quickest way - direct command with flags (no file needed)
repobird run -r your-org/your-repo -p "Fix the login bug where users get stuck on loading screen"

# Simple cloud-agent presets
repobird basic -r your-org/your-repo "Fix a small bug"  # Server resolves the model
repobird pro -r your-org/your-repo "Implement OAuth"    # Server resolves the model

# Push commits to an output branch without opening a PR
repobird run -r your-org/your-repo -p "Update generated docs" --output-branch automation/docs --branch-only

# Self-managed GitLab projects use stored token references, not raw tokens
repobird run -r your-group/your-project -p @task.txt --gitlab-token-reference-id glref_123

# Resend only after reviewing a prompt-risk acknowledgement error
repobird run -r your-org/your-repo -p @reviewed-task.md --acknowledge-prompt-risk

# Retry-safe creation uses an auto-derived key; pass your own key for scripted retries
repobird run -r your-org/your-repo -p @task.txt --idempotency-key task-2026-06-10-auth

# Inside a git repo with an origin remote, the repo can be auto-detected
repobird pro "Fix the login bug where users get stuck on loading screen"

# Or read prompt from a file using @ prefix
echo "Fix the login bug where users get stuck on loading screen" > task.txt
repobird run -r your-org/your-repo -p @task.txt

# Or use a JSON file for more options
echo '{
  "repository": "your-org/your-repo",
  "prompt": "Fix the login bug where users get stuck on loading screen"
}' > fix.json

repobird run fix.json --follow
# That's it. PR will be created automatically. No further action needed.

# Script-friendly wait mode: one JSON object on stdout, stable exit code
repobird run fix.json --wait --json --timeout 45m
```

## 📖 Usage Guide

### Authentication Management

```bash
repobird login          # Interactive login with API key
repobird verify         # Verify your API key is valid
repobird info           # Show authentication status
repobird logout         # Remove stored credentials

# Alternative: Use environment variable
export REPOBIRD_API_KEY=your-api-key

# Optional: disable colored human-readable output
repobird config set color never
```

### Submitting Tasks

```bash
# Single task
repobird run task.json --follow
repobird run task.json --wait --json --timeout 45m
repobird basic "Fix a small bug"
repobird pro "Implement OAuth"
repobird run --basic -r myorg/webapp -p "Fix a small bug"
repobird run --pro -r myorg/webapp -p "Implement OAuth"

# If an identical run was submitted in the last 30 seconds, review first, then force if intentional
repobird run -r myorg/webapp -p @task.txt --force

# From different formats
repobird run task.yaml          # YAML format
repobird run task.md            # Markdown with frontmatter
cat task.json | repobird run -  # From stdin
```

### Discovering Models

Model availability, canonical IDs, and defaults are owned by the RepoBird service. Use the public discovery command before selecting a model in automation:

```bash
repobird models          # Human-readable public catalog
repobird models --json   # Stable JSON catalog for scripts
repobird models list     # Explicit list subcommand
```

When a selected model is supplied, the CLI forwards the exact `opencodeModel` and optional `opencodeProvider` values. It does not infer aliases, choose a default, or fall back after server rejection.

| Command | Use When | Model Selection |
|---|---|---|
| `repobird basic "prompt"` | Quick Basic preset from inside a git repo | Server resolves the model |
| `repobird pro "prompt"` | Quick Pro preset from inside a git repo | Server resolves the model |
| `repobird run --basic -r owner/repo -p "prompt"` | Basic preset with explicit repository | Server resolves the model |
| `repobird run --pro -r owner/repo -p "prompt"` | Pro preset with explicit repository | Server resolves the model |

The `basic` and `pro` commands auto-detect the repository from the current git remote when `-r/--repo` is omitted. After submission, the CLI prints the selected run type; any final model is reported only when returned by the server.

### Scripted Run Waiting

Use `--wait` when automation should block until the created run reaches a terminal state. Combine it with `--json` to keep stdout machine-readable:

```bash
repobird run task.json --wait --json --timeout 45m
```

With `--wait --json`, stdout contains one final JSON object with the final or last observed run, `exitCode`, `status`, `timedOut`, and `error`. Human progress and errors are written to stderr when needed.

Exit-code contract:

| Code | Meaning |
|---:|---|
| `0` | Run reached `completed` |
| `1` | Generic CLI, validation, network, or unexpected error |
| `2` | Authentication/API key error |
| `3` | Quota or credits error |
| `4` | Run reached a non-success terminal state such as `failed` or `cancelled` |
| `5` | `--wait` timed out before a terminal state |

### Monitoring & Management

```bash
# Check status
repobird status                 # List all runs
repobird status RUN_ID          # Check specific run
repobird status --follow RUN_ID # Live updates
repobird logs RUN_ID            # Inspect agent conversation logs
repobird logs RUN_ID --json     # Current log snapshot as JSON
repobird logs RUN_ID --follow   # Poll for new log messages as NDJSON

# Interactive dashboard
repobird tui                    # Launch terminal UI
```

### Machine-Readable Output

Capture only the created run ID with `--quiet` (or `-q`); errors go to stderr:

```bash
RUN_ID=$(repobird run task.json -q)
repobird status "$RUN_ID"
```

Use `--json` for scripting. The flag is available globally and on run-related commands, so both `repobird --json run ...` and `repobird run ... --json` emit parseable JSON without human progress text.

```bash
repobird run -r your-org/your-repo -p "Fix auth" --json
repobird run task.json --dry-run --json
repobird status RUN_ID --json
repobird repo list --json
repobird models --json
```

Run creation emits `schema: "repobird.run.create.v1"` with `operation`, `success`, `run`, `url`, and `request` fields. Dry runs emit `schema: "repobird.run.dry_run.v1"` with `valid` and `request` fields. Development-gated bulk commands use `repobird.bulk.create.v1` and `repobird.bulk.dry_run.v1`.

### Repository Defaults

When repository branch defaults are enabled on the API, the CLI can inspect and update persisted defaults. Per-run flags such as `--base-branch`, `--pr-target-branch`, `--output-branch`, and `--branch-only` still override repository defaults.

```bash
repobird repo list
repobird repo show repo_123
repobird repo defaults repo_123 --base develop --pr-target release
repobird repo defaults repo_123 --clear-base --clear-pr-target
repobird repo defaults repo_123 --clear-output  # branch-only runs generate an output branch
```

### Terminal UI Navigation
<img width="1251" height="723" alt="tui-example" src="https://github.com/user-attachments/assets/263d96bf-2b53-4152-943c-de5529ad40d6" />

The interactive dashboard features a **Miller column layout** inspired by the ranger file manager, providing hierarchical navigation through repositories → runs → details in a three-column view. This intuitive layout allows you to see context at every level while drilling down into specific run details.

| Key | Action |
|-----|--------|
| `Tab` / `→` | Navigate forward between columns |
| `Shift+Tab` / `←` | Navigate backward |
| `↑` / `↓` | Move selection up/down |
| `Enter` | Select item |
| `f` | Fuzzy search in current column |
| `n` | Create new run |
| `r` | Refresh data |
| `?` | Show help |
| `q` | Quit |

### Example Templates

```bash
# Generate example configurations
repobird examples generate minimal -o task.json
repobird examples schema  # View full schema documentation
```

## 📝 Task Configuration

Tasks are defined in JSON, YAML, or Markdown files with two required fields:

- `repository` - Target repository (format: "owner/repo")
- `prompt` - Task description for the AI

### Simple Example

```json
{
  "repository": "myorg/webapp",
  "prompt": "Add user authentication with JWT tokens"
}
```

### Advanced Example

```json
{
  "repository": "myorg/webapp",
  "prompt": "Implement OAuth2 authentication",
  "source": "main",
  "target": "feature/oauth",
  "title": "Add OAuth2 support",
  "context": "Use Google and GitHub as providers",
  "files": ["src/auth/", "config/oauth.json"],
  "opencodeModel": "openrouter/example-model",
  "opencodeProvider": "openrouter",
  "gitlabCredential": {
    "mode": "stored_token_reference",
    "tokenReferenceId": "glref_123"
  }
}
```

Managed GitLab.com repositories may not require `gitlabCredential`. Self-managed
GitLab repositories require a stored token reference; never put raw provider
tokens in task files, prompts, shell history, or logs.

For complete configuration options and examples, see the [Run Configuration Guide](docs/RUN-CONFIG-FORMATS.md).

## 🛡️ Advanced Features

### Smart Caching

- Local caching reduces API calls and improves performance
- Repository and run data cached for quick access
- Automatic cache invalidation on updates

### Retry Logic

- Automatic exponential backoff for transient failures
- Configurable retry attempts and timeouts
- Graceful handling of rate limits

## 📚 Documentation

For the live product documentation, start at [repobird.ai/docs](https://repobird.ai/docs).

### Getting Started
- [RepoBird Docs](https://repobird.ai/docs) - Product guides, GitHub setup, workflow docs, and feature documentation
- [Getting Started Guide](https://repobird.ai/docs/getting-started) - Connect GitHub and trigger your first RepoBird run
- [CLI Quick Start](https://repobird.ai/docs/cli-quickstart) - Install the CLI, authenticate, and submit your first terminal run
- [Installation Guide](docs/INSTALLATION.md) - Platform-specific CLI setup instructions
- [Configuration Guide](docs/CONFIGURATION-GUIDE.md) - Authentication and settings

### User Guides
- [Terminal UI Guide](docs/TUI-GUIDE.md) - Master the interactive dashboard
- [Run Configuration Formats](docs/RUN-CONFIG-FORMATS.md) - Task file examples
- [Common Use Cases](docs/use-cases/README.md) - CI, agent hooks, docs updates, lint/format fixes, tests, and framework-specific automation
- [CI Automation](docs/use-cases/CI.md) - GitHub Actions and GitLab CI examples for RepoBird runs
- [Agent Hooks](docs/use-cases/AGENT-HOOKS.md) - Claude Code, Codex, pre-commit, and scheduled maintenance hook patterns
- [MCP Server](docs/MCP.md) - Typed agent tools via `repobird mcp` and `docs --agents`
- [Language and Framework Recipes](docs/use-cases/LANGUAGE-FRAMEWORK-RECIPES.md) - Starter prompts for common stacks and maintenance tasks
- [Branch Workflow](https://repobird.ai/docs/branch-workflow) - How RepoBird creates branches and pull requests
- [Troubleshooting Guide](docs/TROUBLESHOOTING.md) - CLI troubleshooting
- [Error Messages Guide](https://repobird.ai/docs/error-messages-guide) - Product error codes and recovery steps

### Reference
- [CLI Command Reference](docs/cli-reference.md) - Complete command documentation
- [REST API Reference](https://repobird.ai/docs/api-reference) - Live API reference for RepoBird integrations
- [OpenAPI Specification](https://api.repobird.ai/api/v1/openapi.yaml) - Public OpenAPI YAML for `/api/v1`
- [CLI API Notes](docs/API-REFERENCE.md) - CLI REST client implementation details
- [API Integration Guide](docs/use-cases/API-INTEGRATION.md) - Direct REST examples and guidance for choosing CLI vs API
- [Keyboard Shortcuts](docs/QUICK-REFERENCE.md) - TUI navigation cheat sheet

### Agent Skills
- [RepoBird CLI Skill](.skills/default/SKILL.md) - Installable skill for agents using RepoBird CLI, CI/hooks automation, framework recipes, and API integrations
- [Skill Integration References](.skills/default/references/integrations.md) - Load-on-demand integration guidance used by the RepoBird CLI skill

### Development
- [Architecture Overview](docs/ARCHITECTURE.md) - System design and components
- [Development Guide](docs/DEVELOPMENT-GUIDE.md) - Setup for contributors
- [Testing Guide](docs/TESTING-GUIDE.md) - Test strategies and patterns

## 🤝 Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Development Setup

```bash
# Clone your fork
git clone https://github.com/your-username/repobird-cli.git
cd repobird-cli

# Install dependencies
make deps

# Run tests
make test

# Build locally
make build
```

## 📄 License

This project is licensed under the GNU Affero General Public License v3.0 - see the [LICENSE](LICENSE) file for details.

## 🌟 Support

- **Application Documentation**: [repobird.ai/docs](https://repobird.ai/docs)
- **Technical/Developer Docs**: [docs/](docs/) - Architecture, API reference, development guides
- **Issues**: [GitHub Issues](https://github.com/repobird/repobird-cli/issues)
- **Discussions**: [GitHub Discussions](https://github.com/repobird/repobird-cli/discussions)

## 🙏 Acknowledgments

Built with:
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling

---

Made with ❤️ by the RepoBird team
