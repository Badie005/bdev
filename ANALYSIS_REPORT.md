# Codebase Analysis Report

## Executive Summary
The B.DEV CLI codebase is a Go-based project with a modular structure. While the core logic is reasonably organized, there are significant gaps in testing (17.8% coverage) and several security and code quality issues that need attention. The most critical security issue is the widespread use of `exec.Command` without `context.Context`, posing a risk of zombie processes and inability to cancel long-running operations.

## 1. Code Quality

### Long Functions (>50 lines)
Several functions exceed the recommended 50-line limit, impacting readability and maintainability:
- **`internal/core/git/git.go`**: `ParseStatus` (75 lines) - *Refactoring Recommended*
- **`internal/core/projects/projects.go`**: `Detect` (90 lines)
- **`internal/core/projects/projects_test.go`**: Multiple test functions (Acceptable for tests)
- **`internal/cmd/root/root.go`**: `registerShortcuts` (Likely large)

### Global Mutable State
The application relies on global singletons, which hinders testability:
- **`internal/core/config`**: `globalConfig` variable.
- **`internal/core/session`**: `globalSession` variable.
- **`internal/ai/agents`**: Agent instances (`ReviewerAgent`, etc.) are global variables.

### Missing Error Handling
- **`internal/core/git/git.go`**: The `Remote()` method ignores errors from the git command execution (`url, _ := r.run(...)`).
- **`internal/core/repl/repl.go`**: `EnsureDirectories` and `Help` usages have been flagged as unchecked in historical context.

## 2. Security

### Unsafe Execution
**Critical**: usage of `exec.Command` without `context.Context` was found in multiple locations. This prevents timeout enforcement and cancellation.
- `internal/core/git/git.go`: `run` method and `IsRepo`.
- `internal/core/runner/runner.go`: `execute` method.
- `internal/core/workflow/workflow.go`: `runCmd`.
- `internal/core/session/session.go`: Command execution.

### Unsafe File Permissions
- **`internal/core/workflow/workflow.go`**: Writes files with `0644` (lines 300). For potentially sensitive workflow definitions, `0600` is recommended.
- **`internal/core/projects/projects_test.go`**: Uses `0o644`.

### Secrets
No hardcoded API keys were found in the source code. However, secret management is handled via `internal/core/vault`, which appears secure but needs review of its encryption key storage mechanisms.

## 3. Testing

### Coverage
Overall project coverage is **17.8%**, which is well below the target of 50%.

**Zero Coverage Packages:**
- `internal/cmd` (0.0%) - CLI entry points are untested.
- `internal/ai` (0.0%) - AI integration logic.
- `pkg/ui` (0.0%) - UI components.
- `internal/core/session` (0.0%)
- `internal/core/workflow` (0.0%)
- `internal/core/repl` (0.0%)

**Good Coverage:**
- `internal/core/projects` (~90%)
- `internal/core/vault` (~95%)

### Missing Tests
- Public functions in `pkg/ui` are completely untested.
- `internal/core/git` has some integration tests but mocks have 0% coverage.

## 4. Go Best Practices

### Documentation
- **Missing Godoc Comments**:
  - `internal/core/projects/projects.go`: `Detect`.
  - `internal/core/git/mock.go`: All exported methods.
  - `pkg/ui/components.go`: All exported functions.

### Code Style
- Error strings generally follow conventions (lowercase), but some older code might not.
- Package layout follows standard `internal`/`pkg` structure.

## 5. Performance

### Allocations
- **Slice Preallocation**: `internal/core/git/git.go` functions `ParseStatus`, `ParseLog`, `ParseBranches` use `append` in loops. While `make(..., 0)` is used, estimating capacity would reduce allocations.
- **`internal/core/projects/projects.go`**: `Scan` correctly uses preallocation.

## 6. CI/CD

### Workflows
- **Windows CI**: Configured with `continue-on-error: true`, indicating persistent failures on Windows runners. This needs investigation (likely path separator or shell differences).
- **Security Scans**: `gosec` is enabled but excludes `G304` (File path taint) and `G306` (WriteFile permissions).

## Recommendations (Next Steps)
1. **Refactor Git Package**: Update `Repository` to use `context.Context` and break down `ParseStatus`.
2. **Fix Permissions**: Change file modes to `0600`.
3. **Add Documentation**: Add Godoc comments to `pkg/ui` and mocks.
4. **Boost Coverage**: Write tests for `pkg/ui` and `internal/cmd`.
