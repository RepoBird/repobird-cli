# Configuration Guide

## Overview

Multi-layered configuration system with secure API key management.

## Related Documentation
- **[Development Guide](DEVELOPMENT-GUIDE.md)** - Environment setup
- **[API Reference](API-REFERENCE.md)** - API configuration
- **[Troubleshooting Guide](TROUBLESHOOTING.md)** - Configuration issues

## Configuration Priority

1. **Command-line flags** - Override all settings
2. **Environment variables** - CI/CD friendly
3. **Configuration file** - Persistent settings
4. **Default values** - Built-in fallbacks

## API Key Setup

### Quick Setup
```bash
# Set via command
repobird config set api-key <your-api-key>

# Or via environment
export REPOBIRD_API_KEY=<your-api-key>

# Verify
repobird config get api-key
```

### Storage Methods

**System Keyring (Recommended):**
- Secure native storage
- macOS: Keychain
- Linux: Secret Service
- Windows: Credential Manager

**Permission-Protected File Fallback:**
- Used when keyring is unavailable; also saved as a backup after keyring success.
- Retains AES-256-GCM for compatibility, but the key derives from non-secret machine attributes. Anyone who can read the file and reconstruct those attributes can recover the API key.
- Unix permissions are enforced as 0600 on every save (new directories: 0700). On Windows, restrict directory ACLs to your account.
- Existing files remain readable without re-login. The next write keeps the format and restores owner-only permissions.
- Treat this file and backups as credentials. See [Security Policy](SECURITY.md) for the threat model; no KDF can make public machine identifiers secret.

**Environment Variable:**
```bash
export REPOBIRD_API_KEY=<your-api-key>
```

## Configuration File

**Location:**
- Linux/macOS: `~/.config/repobird/config.yaml` or `$XDG_CONFIG_HOME/repobird/config.yaml`
- Windows: `%USERPROFILE%\.config\repobird\config.yaml`

Legacy `~/.repobird/config.yaml` files are still read for backward compatibility.

**Example:**
```yaml
api_url: https://api.repobird.ai
color: auto
timeout: 45m
debug: false
output_format: table
cache:
  enabled: true
  ttl: 5m
tui:
  theme: dark
  refresh_interval: 5s
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `REPOBIRD_API_KEY` | API authentication key | - |
| `REPOBIRD_API_URL` | API endpoint | `https://api.repobird.ai` |
| `REPOBIRD_COLOR` | Color output mode: `auto`, `always`, or `never` | `auto` |
| `REPOBIRD_ENV` | Environment (prod/dev) | `prod` |
| `REPOBIRD_DEBUG_LOG` | Debug logging (0/1) | `0` |
| `REPOBIRD_TIMEOUT` | Request timeout | `45m` |
| `NO_COLOR` | Disable ANSI color output when set | - |

## CLI Commands

### Managing Configuration
```bash
# Set values
repobird config set api-key <your-api-key>
repobird config set api-url https://custom.url
repobird config set color never

# Get values
repobird config get api-key
repobird config get api-url
repobird config get color

# List all
repobird config list

# Reset to defaults
repobird config reset
```

### Validation
```bash
# Test configuration
repobird config test

# Verify API key
repobird verify
```

## Run Configuration

### Generate Examples
```bash
# View configuration schema
repobird examples schema

# Generate example files
repobird examples generate minimal -o task.json
repobird examples generate run -f yaml -o task.yaml
```

### Supported Formats
- **JSON** - Standard JSON format
- **YAML** - Human-friendly YAML
- **Markdown** - Documentation with YAML frontmatter

### Required Fields
- `repository` - Repository name (owner/repo)
- `prompt` - Task description

### Optional Fields
- `source` - Source branch (defaults to repository's default branch if not specified)
- `target` - Target branch (auto-generated)
- `title` - Run title (auto-generated)
- `runType` - "run" (default); "plan" is development-only during the OpenCode migration
- `context` - Additional instructions
- `files` - Specific files to include
- `model` / `opencodeModel` - Development-only exact model ID from `repobird models`; the server validates and admits it
- `provider` / `opencodeProvider` - Development-only optional provider ID

The CLI does not keep a model catalog or select Basic/Pro defaults locally. Use
`repobird models` or `repobird models --json` for public discovery. Omitted model
and provider fields remain omitted from run requests so the server resolves the
selection. Arbitrary selection through `--model`, `--provider`, their legacy
`--opencode-*` aliases, or task files requires `REPOBIRD_ENV=dev` or
`development`. Use a development server for this experiment. Flags override the
corresponding file preferences; conflicting config aliases are errors.
See [Run Config Formats](RUN-CONFIG-FORMATS.md) for examples.

## Cache Configuration

**Location:**
- `~/.config/repobird/cache/` (Linux/macOS)
- `%LOCALAPPDATA%\repobird\cache\` (Windows)

**Settings:**
```yaml
cache:
  enabled: true
  ttl: 5m          # Memory cache TTL
  max_size: 100MB  # Max cache size
```

**Clear Cache:**
```bash
rm -rf ~/.config/repobird/cache/
```

## Security Best Practices

1. **Never commit API keys** to version control
2. **Use environment variables** in CI/CD
3. **Prefer system keyring** for local storage
4. **Rotate keys regularly**
5. **Use read-only keys** when possible

## Development Configuration

### Local API Server

The CLI uses the following priority order to determine the API URL:
1. `REPOBIRD_API_URL` environment variable (highest priority)
2. `REPOBIRD_ENV=dev` → automatically uses `http://localhost:3000`
3. Config file URL setting
4. Default production API → `https://api.repobird.ai`

`repobird login` is the exception: it ignores persisted custom API URLs and uses production by default unless `REPOBIRD_API_URL` or `REPOBIRD_ENV=dev` is set for that invocation.

```bash
# Option 1: Use dev environment (auto-connects to localhost:3000)
export REPOBIRD_ENV=dev

# Option 2: Specify custom URL (overrides everything)
export REPOBIRD_API_URL=http://localhost:8080

# Option 3: Use ngrok tunnel in dev
export REPOBIRD_ENV=dev
export REPOBIRD_API_URL=https://your-tunnel.ngrok.app
```

### Debug Mode
```bash
export REPOBIRD_DEBUG_LOG=1
repobird tui
# Logs to /tmp/repobird_debug.log
```

### Test Environment
```bash
# Use test config directory
export XDG_CONFIG_HOME=/tmp/test-config
repobird config set api-key test_key
```

## Profiles (Future)

```yaml
profiles:
  default:
    api_key: ${REPOBIRD_API_KEY}
    api_url: https://api.repobird.ai
  
  staging:
    api_key: ${STAGING_API_KEY}
    api_url: https://staging.api.repobird.ai
  
  local:
    api_key: test_key
    api_url: http://localhost:8080
```

Use profile:
```bash
repobird --profile staging status
```

## Troubleshooting

### API Key Not Found
```bash
# Check all sources
repobird config get api-key
echo $REPOBIRD_API_KEY
cat ~/.config/repobird/config.yaml | grep api_key
```

### Permission Denied
```bash
# Fix config directory permissions
chmod 700 ~/.config/repobird
chmod 600 ~/.config/repobird/config.yaml
```

### Keyring Issues
```bash
# Fall back to encrypted file
repobird config set --no-keyring api-key <your-api-key>
```

See **[Troubleshooting Guide](TROUBLESHOOTING.md)** for more solutions.
