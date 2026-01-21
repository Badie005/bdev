# Codebase Analysis Report

## Overview
An automated analysis was performed on the `bdev` Go CLI codebase. Issues were detected across Code Quality, Security, Testing, Best Practices, and Performance categories.

**Overall Test Coverage**: 17.8% (Critical)
**Security**: One critical file permission issue found (Fixed).
**Performance**: Slice allocation optimizations needed (Fixed).

## Detailed Findings

### 1. Code Quality
*   **Dead Code**: Unused `checks` struct allocation in `Detect` function (Fixed).
*   **Functions > 50 lines**:
    *   `internal/cmd/workflow/workflow.go: runCmd` (111 lines)
    *   `internal/core/git/git.go: ParseStatus` (75 lines)
    *   `internal/ai/agents/agents.go: runAgentOnFile` (80 lines)
    *   Several command implementations in `internal/cmd`.
*   **Global Mutable State**:
    *   `internal/ai/agents/agents.go`: Agent variables (`ReviewerAgent` etc).
    *   `pkg/ui/theme.go`: `CurrentTheme`.
    *   `pkg/ui/components.go`: `ProgressBuild`, `StatusLoading`.
*   **Missing Error Handling**:
    *   `projects.go`: `Analyze` ignores `os.Stat` error.
    *   `pkg/ui/components.go`: Unchecked `fmt` calls (Standard for CLI UI but technically unchecked).

### 2. Security
*   **Unsafe File Permissions (FIXED)**:
    *   `internal/core/workflow/workflow.go`: `os.WriteFile` was using `0644`. Changed to `0600`.
*   **Missing Input Validation**:
    *   `git.go`: Git commands rely on proper argument construction. `DeleteBranch` takes user input.
*   **Unsafe HTTP Calls**:
    *   `git.go`: `exec.Command` used without `Context`. Long running git operations cannot be cancelled/timed out.

### 3. Testing
*   **Low Coverage**:
    *   `internal/ai/*`: 0%
    *   `pkg/ui`: 0%
    *   `internal/cmd/*`: 0%
*   **Missing Tests**: Large portions of the codebase (UI, AI, CLI commands) are untested.

### 4. Go Best Practices
*   **Missing Godoc**:
    *   `pkg/ui/components.go`: Many exported functions lacked comments (Partially Fixed).
    *   `internal/ai/agents/agents.go`: Exported methods.
*   **Error Message Capitalization (FIXED)**:
    *   Fixed capitalization of "Ollama" in error messages in `agents.go` and `ai.go`.

### 5. Performance
*   **Unnecessary Allocations (FIXED)**:
    *   `projects.go`: `Detect` was allocating a struct slice on every call. Moved to package-level variable.
*   **Missing Preallocations (FIXED)**:
    *   `projects.go`: `Scan` now preallocates slice.
    *   `git.go`: `ParseStatus`, `ParseLog`, `ParseBranches` now preallocate slices.
*   **Inefficient String Concatenation**:
    *   `pkg/ui/components.go`: `Box.Render` uses `+=` in loop.

## Applied Fixes
The following issues were automatically fixed during this session:
1.  **Security**: Changed `workflow.go` to save files with `0600` permissions.
2.  **Performance**: Added slice preallocation in `projects.go` and `git.go`. Optimized `Detect` in `projects.go`.
3.  **Code Quality**: Fixed error string capitalization in `internal/ai` and `internal/cmd`.
4.  **Best Practices**: Added Godoc comments to core UI components.

## Recommendations
1.  **Increase Test Coverage**: Prioritize adding tests for `internal/ai` and `pkg/ui`.
2.  **Refactor Large Functions**: Break down `runCmd` in `workflow.go` and `ParseStatus` in `git.go`.
3.  **Use Context**: Update `internal/core/git` to use `exec.CommandContext` for timeout/cancellation.
4.  **Refactor Global State**: Consider using dependency injection for Agents and UI Theme to improve testability.
