# Codebase Audit Report

## 1. Code Quality

### Long Functions (> 50 lines)
The following functions exceed the recommended length, making them harder to maintain and test:
- `internal/ai/agents/agents.go`: `runAgentOnFile` (80 lines)
- `internal/core/git/git.go`: `ParseStatus` (75 lines)
- `internal/core/projects/projects.go`: `Detect` (96 lines)
- `internal/cmd/ai/ai.go`: `chatCmd` (76 lines)
- `internal/cmd/root/root.go`: `init` (64 lines), `registerShortcuts` (93 lines)
- `internal/cmd/git/git.go`: `statusCmd` (66 lines), `branchCmd` (64 lines), `stashCmd` (57 lines)
- `internal/cmd/workflow/workflow.go`: `runCmd` (111 lines)
- `internal/cmd/projects/projects.go`: `runCmd` (57 lines)
- `internal/cmd/multi/multi.go`: `execCmd` (59 lines), `gitCmd` (66 lines)
- `pkg/ui/theme.go`: Multiple styling functions (`Primary`, `Secondary`, etc.) are slightly over 50 lines due to repetitive logic.

### Global Mutable State
Usage of global variables can lead to race conditions and makes testing difficult:
- `internal/core/config/config.go`: `globalConfig *Config`
- `internal/core/session/session.go`: `globalSession *Session`
- `internal/ai/memory/memory.go`: `globalMemory *Memory`
- `pkg/ui/theme.go`: `CurrentTheme`

### Missing Error Handling
Errors are explicitly ignored (`_ =`) or not checked in these locations:
- `internal/core/repl/repl.go`: `_ = r.config.EnsureDirectories()`, `_ = r.rootCmd.Help()`
- `internal/core/git/git.go`: `strconv.Atoi` errors ignored when parsing ahead/behind status.
- `internal/cmd/ai/ai.go`: `_ = m.Save()` (marked as non-critical but should be logged).
- `internal/cmd/root/root.go`: `_ = viper.ReadInConfig()`

## 2. Security

### File Permissions
Most sensitive files use `0o600` correctly. However:
- `internal/core/workflow/workflow.go`: `Save` method uses `0644` (readable by all users) for workflow files. If these contain secrets (even encrypted), strict permissions are preferred.
- `internal/core/git/git_test.go`: Uses `0o644` for test files (acceptable for tests).

### Secrets Management
- Secrets are handled via `internal/core/vault` using Argon2 for key derivation and AES-256-GCM for encryption.
- **Risk:** `internal/cmd/workflow/workflow.go` prints "Vault password required" but doesn't strictly enforce input masking in all failure paths (though `term.ReadPassword` is used).

### HTTP & Context
- `internal/ai/engine/client.go` uses `context.WithTimeout`, which is good.
- `internal/ai/agents/agents.go` uses `context.WithCancel(context.Background())`.

## 3. Testing & Coverage

### Critical Coverage Gaps (< 50%)
The following packages have **0% or very low coverage**:
- `internal/ai/agents` (0%)
- `internal/ai/engine` (0%)
- `internal/ai/memory` (0%)
- `internal/cmd/*` (All CLI commands: 0%)
- `internal/core/multi` (0%)
- `internal/core/repl` (0%)
- `internal/core/session` (0%)
- `internal/core/workflow` (0%)
- `pkg/ui` (0%)
- `internal/core/git` (42.1%)

### Good Coverage
- `internal/core/config` (83.3%)
- `internal/core/projects` (89.0%)
- `internal/core/vault` (88.9%)

## 4. Go Best Practices

### Missing Godoc
Many exported functions lack documentation comments:
- `internal/core/projects/projects.go`: `Detect`
- `pkg/ui/theme.go`: `Primary`, `Secondary`, `Success`, `Warning`, `Error`
- `pkg/ui/components.go`: `MessageSuccess`, `PrintWelcome`, `NewSpinner`

### Error Strings (ST1005)
Capitalized error strings found (should be lowercase):
- `internal/ai/agents/agents.go`: "Ollama is not running..."
- `internal/cmd/ai/ai.go`: "Ollama is not running..."

## 5. Performance

### Slice Allocations
Usage of `append` in loops without preallocation (potential performance cost):
- `internal/core/repl/completer.go`: `matches`, `files`, `dirs` appended in loops.
- `internal/core/git/git.go`: `commits`, `branches` appended without capacity hint.
- `internal/core/workflow/workflow.go`: `result.Steps` appended.

## 6. CI/CD

### Workflows
- `.github/workflows/ci.yml` is configured for Ubuntu, Windows, and macOS.
- **Security Check:** `gosec` is configured but excludes `G306` (file permissions) and `G304` (file inclusion). This requires manual verification of all file I/O, which this audit has performed.

## Recommendations
1.  **Increase Test Coverage**: Prioritize `internal/ai` and `internal/core/workflow` as they contain complex logic.
2.  **Refactor Long Functions**: Break down `projects.Detect` and `workflow.runCmd` into smaller helpers.
3.  **Audit Permissions**: Change `internal/core/workflow/workflow.go` to use `0600` for file saving if workflows contain sensitive data.
4.  **Linting**: Enable a linter to catch ST1005 (error strings) and unhandled errors automatically.
