# Crush Development Guide

## Project Overview

Crush is a terminal-based AI coding assistant built in Go by
[Charm](https://charm.land). It connects to LLMs and gives them tools to read,
write, and execute code. It supports multiple providers (Anthropic, OpenAI,
Gemini, Bedrock, Copilot, Hyper, MiniMax, Vercel, and more), integrates with
LSPs for code intelligence, and supports extensibility via MCP servers and
agent skills.

The module path is `github.com/charmbracelet/crush`.

## Architecture

```
main.go                            CLI entry point (cobra via internal/cmd)
internal/
  app/app.go                       Top-level wiring: DB, config, agents, LSP, MCP, events
  cmd/                             CLI commands (root, run, login, models, stats, sessions)
    root.go                        cobra root command, global flags, subcommand wiring
    run.go                         "crush run" non-interactive mode
  config/
    config.go                      Config struct, context file paths, agent definitions
    load.go                        crush.json loading and validation
    provider.go                    Provider configuration and model resolution
    store.go                       ConfigStore: threadsafe config with file locking + overrides + auto-reload
    resolve.go                     Path resolution (working dir, data dir, config dirs)
  agent/
    agent.go                       SessionAgent: runs LLM conversations per session
    coordinator.go                 Coordinator: manages named agents ("coder", "task")
    hooked_tool.go                 Decorator that runs PreToolUse hooks before tool execution
    prompts.go                     Loads Go-template system prompts
    templates/                     System prompt templates (coder.md.tpl, task.md.tpl, etc.)
    tools/                         All built-in tools (bash, edit, view, grep, glob, etc.)
      mcp/                         MCP client integration (init, tools, resources, prompts)
    agentic_fetch_tool.go          Agent-based web fetch tool (AI sub-agent for complex fetch)
    loop_detection.go              Detects agent loops (repeated tool calls)
    run_marker.go                  Run ID management
    notify/                        Agent notification types (RunComplete, etc.)
    hyper/                         Hyper provider integration (embedded provider.json)
  backend/                         Transport-agnostic business logic layer
    backend.go                     Backend struct: manages workspaces, delegates to app.App
    agent.go                       Agent dispatch, cancel, session management
    events.go                      Event subscription, LSP/MCP state queries
    permission.go                  Permission approval/deny operations
    filetracker.go                 File tracking operations
    session.go                     Session CRUD via backend
    config.go                      Workspace config access
    testing.go                     Test helpers (InsertWorkspaceForTest, RegisterClientForTesting)
  hooks/                           Hook engine: runs user shell commands on hook events
    hooks.go                       Decision types, aggregation logic, event constants
    runner.go                      Parallel hook execution, timeout, dedup (abandonGrace=1s)
    input.go                       Stdin payload builder, env vars, stdout parsing
  session/session.go               Session CRUD backed by SQLite
  message/                         Message model and content types (attachments, content blocks)
  db/                              SQLite via sqlc, with migrations
    sql/                           Raw SQL queries (consumed by sqlc)
    migrations/                    Schema migrations
    connect.go                     Database connection management (CGO + modernc/ncruces drivers)
  lsp/                             LSP client manager, auto-discovery, on-demand startup
    client.go                      Single LSP client lifecycle
    manager.go                     Manages multiple LSP clients by language
    handlers.go                    LSP notification/request handlers
    util/edit.go                   Text edit application from LSP responses
  ui/                              Bubble Tea v2 TUI (see internal/ui/AGENTS.md)
  permission/                      Tool permission checking and allow-lists
  skills/                          Skill file discovery and loading
    catalog.go                     Built-in skill catalog
    manager.go                     Skill discovery and lifecycle
    tracker.go                     Tracks which skills have been loaded per session
    embed.go                       Embedded skill files (builtin)
  shell/                           Cross-platform shell execution
    shell.go                       Shell interface with POSIX emulation (mvdan.cc/sh/v3)
    run.go                         Synchronous shell execution
    dispatch.go                    Command dispatch with env setup
    background.go                  Background job management
    coreutils.go                   Built-in core utilities (jq, expand)
    jq.go                          jq builtin for JSON processing (no external dependency)
  workspace/                       Workspace abstraction (two implementations)
    workspace.go                   Workspace interface for frontends (TUI, CLI)
    app_workspace.go               Wraps local app.App instance
    client_workspace.go            Wraps HTTP client SDK (remote crush server)
  server/                          HTTP server over Unix socket / Windows named pipe
    server.go                      mux setup, SSE, agent dispatch endpoints
    events.go                      SSE event stream
    proto.go                       HTTP protocol types
  client/                          Client SDK for connecting to remote crush server
    client.go                      HTTP client for server API
    proto.go                       Protocol message types
  proto/                           Shared types between client and server
    proto.go                       Message/request/response types
    agent.go, session.go, etc.     Domain-specific protocol types
  pubsub/                          In-process pub/sub event broker
    broker.go                      Generic pub/sub with two delivery modes (best-effort + must-deliver)
  event/                           Telemetry (PostHog)
  filetracker/                     Tracks files read/written per session
  history/                         File read/history tracking service
  commands/                        Command history tracking
  lock/                            Cross-process file locking (flock on Unix)
  log/                             HTTP request logging middleware
  format/                          Formatting utilities (spinner)
  stringext/                       String manipulation utilities
  version/                         Version constant
  ansiext/                         ANSI terminal utilities
  update/                          Self-update mechanism
```

### Key Dependency Roles

- **`charm.land/fantasy`**: LLM provider abstraction layer. Handles protocol
  differences between Anthropic, OpenAI, Gemini, etc. Used in `internal/app`
  and `internal/agent`.
- **`charm.land/bubbletea/v2`**: TUI framework powering the interactive UI.
- **`charm.land/lipgloss/v2`**: Terminal styling.
- **`charm.land/glamour/v2`**: Markdown rendering in the terminal.
- **`charm.land/catwalk`**: Snapshot/golden-file testing for TUI components.
- **`charm.land/fang/v2`**: SSH-based remote sessions.
- **`sqlc`**: Generates Go code from SQL queries in `internal/db/sql/`.
- **`mvdan.cc/sh/v3`**: POSIX shell interpreter (cross-platform, no bash needed).

### Key Patterns

- **Config is a Service**: accessed via `config.ConfigStore`, not global state.
  Threadsafe via `sync.Mutex` + cross-process `lock.File` (flock). Supports
  auto-reload and `RuntimeOverrides`.
- **Tools are self-documenting**: each tool has a `.go` implementation and a
  `.md` description file in `internal/agent/tools/`.
- **System prompts are Go templates**: `internal/agent/templates/*.md.tpl`
  with runtime data injected.
- **Context files**: Crush reads AGENTS.md, CRUSH.md, CLAUDE.md, GEMINI.md
  (and `.local` variants) from the working directory for project-specific
  instructions (see `config.defaultContextPaths`).
- **Persistence**: SQLite + sqlc. All queries live in `internal/db/sql/`,
  generated code in `internal/db/`. Migrations in `internal/db/migrations/`.
  Two SQLite drivers available: `modernc.org/sqlite` (CGO-free) and
  `ncruces/go-sqlite3` (CGO, more performant).
- **Pub/sub**: `internal/pubsub` for decoupled communication between agent,
  UI, and services. Two delivery modes: best-effort (`Publish`, drops under
  contention — used for token deltas) and bounded-blocking
  (`PublishMustDeliver`, hard timeout — used for terminal events).
- **Hooks**: User-defined shell commands in `crush.json` that fire before
  tool execution. The engine (`internal/hooks/`) is independent of fantasy
  and agent — it takes inputs, runs commands, returns decisions. The
  `hookedTool` decorator in `internal/agent/hooked_tool.go` wraps tools at
  the coordinator level. Hooks run before permission checks. `HaltExitCode`
  (49) halts the entire turn.
- **CGO disabled**: builds with `CGO_ENABLED=0` and
  `GOEXPERIMENT=greenteagc`.
- **Workspace abstraction**: two implementations of the `workspace.Workspace`
  interface — `app_workspace` (local, wraps `app.App`) and `client_workspace`
  (remote, wraps HTTP client). Frontends (TUI, CLI) interact through this
  interface.
- **Backend layer**: `internal/backend` provides transport-agnostic business
  logic consumed by both the HTTP server (`internal/server`) and ACP protocol.
  Manages workspaces with creation holds, client tracking, and deterministic
  dedup via `pathIndex`.
- **Skills system**: Built-in skills (`crush-config`, `crush-hooks`, `jq`)
  embedded via `embed.go`. Custom skills in `.agents/skills/`. Skills are
  discovered per-workspace, tracked per-session, and loaded on demand.
- **Shell**: cross-platform POSIX shell emulation via `mvdan.cc/sh/v3`.
  Includes built-in `jq` support and environment markers (`CRUSH=1`,
  `AGENT=crush`, `AI_AGENT=crush`).

## Build/Test/Lint Commands

- **Build**: `go build .` or `go run .`
- **Install**: `task install` (includes version injection via git tags)
- **Test**: `task test` or `go test -race -failfast ./...` (run single test:
  `go test ./internal/llm/prompt -run TestGetContextFromPaths`)
- **Record tests (VCR cassettes)**: `task test:record` (deletes then recreates
  cassettes in `internal/agent/testdata/`)
- **Update Golden Files**: `go test ./... -update` (regenerates `.golden`
  files when test output changes)
  - Update specific package:
    `go test ./internal/tui/components/core -update` (in this case,
    we're updating "core")
- **Lint**: `task lint` (golangci-lint + log message capitalization check)
- **Lint + fix**: `task lint:fix`
- **Format**: `task fmt` (`gofumpt -w .`)
- **Modernize**: `task modernize` (runs `modernize` which makes code
  simplifications)
- **Dev**: `task dev` (runs with profiling enabled via `CRUSH_PROFILE=true`)
- **Schema**: `task schema` (generates `schema.json` from `crush.json` struct)
- **Swagger**: `task swag` (generates OpenAPI spec from swag annotations)
- **Hyper provider**: `task hyper` (regenerates embedded `provider.json`)
- **Dependency update**: `task deps` (updates Fantasy and Catwalk, bypasses Go
  proxy with `GOPROXY=direct`)
- **Release**: `task release` (requires clean main branch with passing CI,
  creates signed semver tag)

## Code Style Guidelines

- **Imports**: Use `goimports` formatting, group stdlib, external, internal
  packages.
- **Formatting**: Use gofumpt (stricter than gofmt), enabled in
  golangci-lint. Active formatters in `.golangci.yml`: `gofumpt`, `goimports`.
- **Naming**: Standard Go conventions — PascalCase for exported, camelCase
  for unexported.
- **Types**: Prefer explicit types, use type aliases for clarity (e.g.,
  `type AgentName string`).
- **Error handling**: Return errors explicitly, use `fmt.Errorf` for
  wrapping. Common errors are declared as package-level `var Err*` sentinels.
- **Context**: Always pass `context.Context` as first parameter for
  operations.
- **Interfaces**: Define interfaces in consuming packages, keep them small
  and focused.
- **Structs**: Use struct embedding for composition, group related fields.
- **Constants**: Use typed constants with iota for enums, group in const
  blocks.
- **Testing**: Use testify's `require` package, parallel tests with
  `t.Parallel()`, `t.SetEnv()` to set environment variables. Always use
  `t.Tempdir()` when in need of a temporary directory. This directory does
  not need to be removed.
- **JSON tags**: Use snake_case for JSON field names.
- **File permissions**: Use octal notation (0o755, 0o644) for file
  permissions.
- **Log messages**: Log messages must start with a capital letter (e.g.,
  "Failed to save session" not "failed to save session").
  - This is enforced by `task lint:log` which runs as part of `task lint`.
- **Comments**: End comments in periods unless comments are at the end of the
  line.
- **Packages with test helpers**: Some packages expose public testing helpers
  in a `testing.go` file (e.g., `backend.InsertWorkspaceForTest`,
  `backend.RegisterClientForTesting`). These are available to external test
  packages by importing the package directly (not a `_test` build).
- **Linters disabled**: `errcheck`, `ineffassign`, `unused` are explicitly
  disabled in `.golangci.yml`.
- **Active linters**: `bodyclose`, `goprintffuncname`, `misspell`, `noctx`,
  `nolintlint`, `rowserrcheck`, `sqlclosecheck`, `staticcheck`, `tparallel`,
  `whitespace`.

## Testing with Mock Providers

When writing tests that involve provider configurations, use the mock
providers to avoid API calls:

```go
func TestYourFunction(t *testing.T) {
    // Enable mock providers for testing
    originalUseMock := config.UseMockProviders
    config.UseMockProviders = true
    defer func() {
        config.UseMockProviders = originalUseMock
        config.ResetProviders()
    }()

    // Reset providers to ensure fresh mock data
    config.ResetProviders()

    // Your test code here - providers will now return mock data
    providers := config.Providers()
    // ... test logic
}
```

## Formatting

- ALWAYS format any Go code you write.
  - First, try `gofumpt -w .`.
  - If `gofumpt` is not available, use `goimports`.
  - If `goimports` is not available, use `gofmt`.
  - You can also use `task fmt` to run `gofumpt -w .` on the entire project,
    as long as `gofumpt` is on the `PATH`.
- HTML/CSS/JS files in `internal/cmd/stats/` use `task fmt:html` (prettier).

## Comments

- Comments that live on their own lines should start with capital letters and
  end with periods. Wrap comments at 78 columns.

## Committing

- ALWAYS use semantic commits (`fix:`, `feat:`, `chore:`, `refactor:`,
  `docs:`, `sec:`, etc).
- Try to keep commits to one line, not including your attribution. Only use
  multi-line commits when additional context is truly necessary.

## Working on the TUI (UI)

Anytime you need to work on the TUI, read `internal/ui/AGENTS.md` before
starting work.

## Nix / Direnv

- The repository includes `flake.nix` and `.envrc` for Nix-based development
  environments. Use `direnv allow` at the repo root to activate.

## SQLite and sqlc

- Schema migrations live in `internal/db/migrations/` as numbered SQL files.
- Raw SQL queries are in `internal/db/sql/` (consumed by sqlc).
- Generated Go code goes to `internal/db/` with `sqlc.yaml` controlling
  generation. After modifying queries or schema, run `sqlc generate`.
- Two SQLite drivers available: `modernc` (default, CGO-free) and `ncruces`
  (CGO, more performant). See `internal/db/connect_modernc.go` and
  `internal/db/connect_ncruces.go`.

## Cross-Platform

- `internal/shell` uses `mvdan.cc/sh/v3` for POSIX shell emulation on all
  platforms (including Windows). Use forward slashes for paths.
- `internal/cmd/root_other.go` and `internal/cmd/root_windows.go` handle
  platform-specific CLI setup.
- Server networking uses Unix sockets on Linux/macOS and named pipes on
  Windows (`internal/server/net_other.go` / `net_windows.go`).

## Profiling

- Set `CRUSH_PROFILE=true` to enable pprof endpoints on `localhost:6060`.
- Profile commands: `task profile:cpu`, `task profile:heap`,
  `task profile:allocs`.

## Non-Obvious Patterns & Gotchas

- **Test helper pattern**: `testing.go` files in non-test packages export
  functions (like `InsertWorkspaceForTest`) that are only used by tests in
  *other* packages. These are full exported symbols, not test-only build
  constraints.
- **CI builds**: `go mod tidy` MUST produce no diff (enforced in CI with
  `git diff --exit-code`).
- **Race detector**: `task test` always runs with `-race -failfast`.
- **Onboarding test mode**: `task run:onboarding` uses isolated tmp dirs for
  data and config.
- **Catwalk testing**: Uses `CATWALK_URL` env var for snapshot testing. Try
  `task run:catwalk` when working on golden-file tests.
- **Pub/sub semantics**: `Publish` is lossy under contention (drops events
  with a warning log). `PublishMustDeliver` has a hard timeout per
  subscriber. Never use `Publish` for terminal events that must not be lost.
- **Hook halting**: Exit code 49 halts the entire agent turn (not just the
  current tool). It occupies the gap between generic errors (1-30) and
  sysexits (64-78) to avoid accidental matches.
- **Locking order in Backend**: `Backend.mu` is always acquired before
  `Workspace.clientsMu` when both are held.
- **CGO alternatives**: The test and build configs set `CGO_ENABLED=0` and
  `GOEXPERIMENT=greenteagc` as defaults. The lint task explicitly clears
  `GOEXPERIMENT` because golangci-lint doesn't support it.
- **Shell env markers**: Every spawned shell gets `CRUSH=1`, `AGENT=crush`,
  and `AI_AGENT=crush` set unconditionally.
