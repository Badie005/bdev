# Codebase Analysis Report

## 1. Code Quality
*   **Functions exceeding 50 lines:**
    *   `internal/cmd/projects/projects.go`: `runCmd` (approx. 55 lines).
    *   `internal/cmd/multi/multi.go`: `execCmd` (70+ lines), `gitCmd` (60+ lines).
    *   `internal/core/git/git.go`: `ParseStatus` (65 lines).
*   **Global Mutable State:**
    *   `internal/cmd/multi/multi.go`: Package-level variables `filterType`, `filterName`, `concurrency`.
    *   `pkg/ui/theme.go`: `CurrentTheme` is a global variable.
*   **Hardcoded Values:**
    *   `internal/cmd/projects/projects.go`: Hardcoded scripts/commands ("dev", "start", "test", "build", "npm").
    *   `internal/ai/engine/client.go`: Hardcoded default BaseURL "http://localhost:11434".
*   **Duplicated Logic:**
    *   `internal/cmd/multi/multi.go`: `execCmd` and `gitCmd` share significant logic for context setup, signal handling, and result reporting.

## 2. Security
*   **Unsafe File Permissions:**
    *   `internal/core/workflow/workflow.go`: `os.WriteFile` uses `0644`. It is recommended to use `0600` for potential sensitive data or `0644` only if explicitly public.
    *   `internal/core/git/git_test.go`, `internal/core/projects/projects_test.go`: Use `0644`.
*   **Input Validation:**
    *   `internal/cmd/projects/projects.go`: `openCmd` takes `args[0]` and uses it in `filepath.Join` without explicit sanitization (though `filepath.Join` mitigates some traversal, explicit check is better).
    *   `internal/core/git/git.go`: `Open(path)` checks `IsRepo` but does not validate path safety.
*   **Missing Context in Operations:**
    *   `internal/core/git/git.go`: The `run` method uses `exec.Command` without `context.Context`, making Git operations immune to cancellation or timeouts.
*   **Ignored Errors:**
    *   `internal/core/git/git.go`: `Remote()` ignores error return from `r.run`.

## 3. Testing
*   **Low Test Coverage:**
    *   Overall coverage is **17.8%**.
    *   Many critical packages have 0% coverage or very low coverage (e.g., `internal/core/git`, `internal/cmd/...`).
*   **Test Quality:**
    *   `internal/core/git/git_test.go` uses hardcoded expected outputs which might be brittle.

## 4. Go Best Practices
*   **Unchecked Errors:**
    *   `internal/ai/engine/client.go`: `streamChat` ignores the error from `io.ReadAll(resp.Body)`.
    *   `internal/core/git/git.go`: `Remote()` ignores errors.
*   **Context Usage:**
    *   HTTP clients in `internal/ai/engine` correctly use `NewRequestWithContext`.
    *   However, Git operations (`internal/core/git`) lack Context propagation.

## 5. Performance
*   **Unnecessary Allocations:**
    *   `internal/core/git/git.go`: `ParseLog` and `ParseBranches` allocate slices with capacity 0 (`make([]T, 0)`), then append in a loop where the number of lines is known (or bounded by `len(lines)`).
    *   `internal/cmd/multi/multi.go`: `gitCmd` filters projects by appending to a new slice without preallocation.

## 6. CI/CD
*   **Security Checks:**
    *   `.github/workflows/ci.yml`: The `security` job has `continue-on-error: true`, meaning security failures (gosec) will not fail the build.
    *   `gosec` arguments exclude `G304` (File path taint) and `G306` (WriteFile permissions), effectively suppressing warnings about the issues found above.
