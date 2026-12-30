# gzh-cli-mcp-plugin

## Development workflow

Agents follow `gzh-cli-devbox:AGENTS.md#development-workflow` for the shared
board, worktree lifecycle and verification rules. Use this repository's
`.ce/task-runtime.yaml` and keep cards and receipts in the DevBox.
For documentation edits, check the diff and relevant links or configuration.

- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

This file provides guidance to Claude Code when working with code in this repository.

---

Use [the CI declaration](dva.yml) and `dva ci --list` to choose a gate.
Follow `quality:verification-workflow` for evidence. The optional `dva ci context`
profile requires CE and checks resolved documentation references locally.

## CLI output policy

Declare each new command with the core v2 API and keep the actual command tree
covered by `TestOutputPolicy` in the GitHub test profile. Follow the [output contract](docs/cli-output.md)
for format selection, safe projections and export behavior. Use `--output-file`
for export destinations and `--details` for detailed validation results.

## Quick Start (30s scan)

**Binary**: `mcp-plugin` (MCP Plugin Management CLI)
**Status**: Initial stage - project structure only
**Architecture**: Clean Architecture + Hexagonal (Ports & Adapters)
**Go Version**: 1.26+

MCP plugin management tool for Claude Code integration:
- **List**: Show installed MCP servers
- **Enable/Disable**: Toggle MCP servers
- **Status**: Check MCP server status
- **Config**: Manage MCP configuration

---

## Top 10 Commands

| Command | Purpose | Usage |
|---------|---------|-------|
| `make build` | Build binary | Before testing |
| `make test` | Run all tests | Quick validation |
| `make validate` | fmt + lint + test | Pre-commit |
| `make fmt` | Format code | Before commit |
| `make lint` | Run golangci-lint | Fix issues |
| `make clean` | Clean artifacts | Fresh start |
| `make help` | Show all targets | Reference |

---

## Absolute Rules (DO/DON'T)

### DO
- Use `gzh-cli-core` for common utilities
- Follow Clean Architecture layers
- Run `make validate` before every commit
- Keep files < 300 lines (~10KB)
- Test coverage target: 80%+

### DON'T
- Import external libraries in domain layer
- Add CGO dependencies
- Bypass use cases (CLI -> infrastructure directly)
- Modify Claude Code internals directly

---

## Directory Structure

```
.
├── cmd/mcp-plugin/      # CLI entry (Presentation)
├── pkg/
│   ├── domain/          # Core logic (NO external deps)
│   │   └── mcp/         # MCP types and interfaces
│   ├── application/     # Use cases + ports
│   │   └── usecase/     # list, enable, disable, status
│   └── infrastructure/  # Adapters + repos
│       ├── claudeconfig/# ~/.claude/settings.json parser
│       └── plugincache/ # Plugin cache reader
├── internal/            # Private utilities
└── Makefile
```

---

## Claude Code Integration

### Configuration Files

- `~/.claude/settings.json` - Main settings with `enabledPlugins`
- `~/.claude/plugins/cache/{publisher}/{plugin}/{version}/` - Plugin cache
- `.claude-plugin/plugin.json` - Plugin metadata
- `.mcp.json` - MCP server configuration

### MCP Server Types

1. **Command-based**: `npx -y @package/mcp-server`
2. **Python-based**: `uvx --from git+... package start-mcp-server`
3. **HTTP-based**: Remote API endpoints

---

## Shared Library (gzh-cli-core)

```go
import (
    "github.com/gizzahub/gzh-cli-core/logger"
    "github.com/gizzahub/gzh-cli-core/errors"
    "github.com/gizzahub/gzh-cli-core/config"
)
```

---

## Git Commit Format

```
{type}({scope}): {imperative verb} {what}
```

**Scopes**: `domain`, `application`, `infrastructure`, `cli`, `build`, `docs`, `test`

---

## Project Status

- **Current Phase**: Initial - Project structure
- **MVP Scope**: list, status, enable/disable commands
- **Next Milestone**: Read-only operations

---

**Last Updated**: 2025-12-27
