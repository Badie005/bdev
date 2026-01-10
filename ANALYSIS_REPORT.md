# Codebase Analysis Report

## 1. Code Quality

### Large Functions (> 50 lines)
- **`internal/ai/agents/agents.go`**: `runAgentOnFile` (approx. 60 lines).
- **`internal/core/projects/projects.go`**: `Scan` function is complex and exceeds 50 lines.
- **`internal/core/git/git.go`**: `ParseStatus` and `ParseLog` are dense and long.

### Unchecked Errors
- **`internal/ai/memory/memory.go`**: `_ = globalMemory.Load()` ignores errors.
- **`internal/core/repl/repl.go`**: `_ = r.config.EnsureDirectories()` and `_ = r.rootCmd.Help()`.
- **`internal/core/git/git.go`**: `strconv.Atoi` errors are ignored in `ParseStatus`.
- **`internal/cmd/ai/ai.go`**: `_ = m.Save()` ignored.

### Global Mutable State
- **`internal/ai/agents/agents.go`**: `ReviewerAgent`, `ExplainerAgent`, etc., and `client` are global variables.
- **`internal/ai/memory/memory.go`**: `globalMemory`.
- **`internal/core/config/config.go`**: `globalConfig`.
- **`internal/core/session/session.go`**: `globalSession`.
- **`pkg/ui/theme.go`**: `CurrentTheme` is a global variable.

### Hardcoded Values
- **Prompts**: `internal/ai/agents/agents.go` contains large hardcoded prompt strings.
- **File Permissions**: `0755` and `0644` are hardcoded in `internal/core/workflow/workflow.go` and `internal/core/projects/projects.go`.
- **Timeouts**: `internal/ai/engine/client.go` hardcodes `2*time.Second` and `10*time.Second` timeouts.

## 2. Security

### Gosec Findings (High Confidence)
- **G204 (Subprocess Execution)**:
  - `internal/core/workflow/workflow.go`: Executing shell commands from workflow steps.
  - `internal/cmd/projects/projects.go`: Executing `code`, `npm`, `go` with arguments derived from variables.
- **G304 (File Inclusion)**:
  - `internal/core/workflow/workflow.go`, `internal/core/session/session.go`, `internal/core/projects/projects.go`, `internal/ai/agents/agents.go`: Using variable paths in `os.ReadFile`.
- **G301 (Directory Permissions)**:
  - `internal/core/workflow/workflow.go`, `internal/core/session/session.go`, `internal/core/config/config.go`, `internal/ai/memory/memory.go`: Creating directories with `0755` permissions.
- **G306 (File Permissions)**:
  - `internal/core/workflow/workflow.go`: `os.WriteFile` uses `0644` (should be `0600` for sensitive data, though workflows might not be sensitive).

### Other Security Issues
- **Unsafe HTTP**: `internal/ai/engine/client.go` uses `http.Client`. While it has timeouts, it should ideally allow the caller to configure the transport or client.

## 3. Testing

### Low Coverage (<50%)
- **`internal/ai/*`**: 0% coverage.
- **`internal/cmd/*`**: 0% coverage.
- **`pkg/ui`**: 0% coverage.
- **`internal/core/git`**: 42.1% coverage.
- **`internal/core/multi`**: 0% coverage.
- **`internal/core/repl`**: 0% coverage.
- **`internal/core/session`**: 0% coverage.
- **`internal/core/workflow`**: 0% coverage.

### Missing Tests
- **Public Functions**: `pkg/ui` public functions (`Primary`, `Secondary`, `AnimateStatus`) have no tests.
- **Agents**: `internal/ai/agents` logic is completely untested.

## 4. Go Best Practices

### Godoc Comments
- **Missing**:
  - `internal/core/projects/projects.go`: `Detect`.
  - `pkg/ui/theme.go`: All color functions (`Primary`, `Secondary`, etc.).
  - `pkg/ui/components.go`: `MessageSuccess`, `PrintWelcome`, `AnimateStatus`, etc.

### Error Messages
- **Capitalization**: `fmt.Errorf("Ollama..."` in `internal/ai/agents/agents.go` and `internal/cmd/ai/ai.go` violates ST1005.

### Context Usage
- **Missing Propagation**: `internal/ai/agents/agents.go` creates `context.Background()` inside `runAgentOnFile` instead of accepting it as an argument.

## 5. Performance

### Allocations
- **Slice Appending**:
  - `internal/ai/agents/agents.go`: `info = append(info, ...)`
  - `internal/core/git/git.go`: `status.Staged = append(...)`, `commits = append(...)`.
  - `internal/core/workflow/workflow.go`: `result.Steps = append(...)`.
  - These loops do not preallocate slices, potentially causing unnecessary allocations.

## 6. CI/CD

- **Workflows**: `.github/workflows/ci.yml` is present and functional.
- **Linter**: configured in `ci.yml`.
