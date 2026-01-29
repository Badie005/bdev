# Codebase Analysis Report

## 1. Code Quality

### Functions Exceeding 50 Lines
The following functions exceed the recommended length of 50 lines, making them harder to maintain and test:
- **`ParseStatus`** in `internal/core/git/git.go` (75 lines).

### Global Mutable State
Several global variables were identified, which can lead to race conditions and testing difficulties:
- **`internal/cmd/multi/multi.go`**: `var filtered []projects.Project`, `var gitProjects []projects.Project`
- **`internal/cmd/root/root.go`**: `var cfgFile string`, `var rootCmd`, `var fix bool`
- **`internal/cmd/secrets/secrets.go`**: `var v *vault.Vault`, `var value string`
- **`internal/core/projects/projects.go`**: The `checks` slice in `Detect` is re-allocated on every call but effectively acts as static configuration.

### Hardcoded Values
- **`internal/core/config/config.go`**: Hardcoded URL `http://localhost:11434` (Ollama default).
- **`internal/core/git/mock.go`**: Hardcoded test URL `https://github.com/test/repo.git`.

## 2. Security

### Unsafe File Permissions
- **`internal/core/workflow/workflow.go`**: Workflows are saved using `0644` permissions (`os.WriteFile`). Since workflows may contain sensitive info or be executed, `0600` is recommended.
- **`gosec` Configuration**: The CI configuration explicitly excludes `G306` (WriteFile permissions) and `G304` (File path taint), potentially hiding security risks.

### Input Validation & Path Traversal
- **`internal/cmd/projects/projects.go`**:
    - `openCmd`, `runCmd`, and `describeCmd` take user input (`args[0]`) and directly use it in `filepath.Join(cfg.Paths.Projects, projectName)`. This is vulnerable to path traversal (e.g., `../`) if not sanitized.

### Unsafe HTTP Calls
- **`internal/ai/engine/client.go`**: Correctly uses `http.NewRequestWithContext`. No issues found here.

## 3. Testing

### Coverage Deficiencies
- **Zero Coverage**: `pkg/ui` (0%), `internal/cmd/*` (0%), `internal/ai/*` (0%).
- **Low Coverage**: `internal/core/git` (42.1%).
- **Adequate Coverage**: `internal/core/projects` (89.0%), `internal/core/vault` (88.9%).

### Missing Tests
- **`pkg/ui`**: All exported functions (e.g., `Render`, `MessageSuccess`, `NewSpinner`) lack tests.
- **`internal/core/git`**: Missing tests for many exported functions: `LogGraph`, `Diff`, `DiffStat`, `Push`, `Pull`, `Fetch`, `CreateBranch`, `SwitchBranch`, `DeleteBranch`, `Stash`, `Reset`.

### Test Structure
- **Good**: `internal/core/projects` uses table-driven tests extensively.

## 4. Go Best Practices

### Context Usage
- **Missing Context**: `internal/core/git/git.go`'s `run` method uses `exec.Command` instead of `exec.CommandContext`. This prevents cancellation of long-running git operations.
- **Missing Context**: `internal/core/workflow/workflow.go`'s `executeStep` also uses `exec.Command` without context.

### Error Handling
- **`internal/core/git/git.go`**: The `run` method returns generic error strings.

## 5. Performance

### Allocations
- **`internal/core/projects/projects.go`**: `Scan` function uses `make([]Project, 0)` but then loops over `entries`. It should preallocate `make([]Project, 0, len(entries))` to avoid slice resizing.
- **`internal/core/projects/projects.go`**: The `Detect` function defines and allocates the `checks` slice struct on every invocation. This should be moved to a package-level variable.

## 6. CI/CD

### Workflow Issues
- **Windows Flakiness**: The `test` job in `.github/workflows/ci.yml` has `continue-on-error: true` for Windows, indicating unresolved stability issues.
- **Security Scans**: The `gosec` job excludes important checks (`G304`, `G306`).
