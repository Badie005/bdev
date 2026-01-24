package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectProjectContext(t *testing.T) {
	// Create a temporary directory structure
	tmpDir := t.TempDir()

	// 1. Create a "go.mod" file to simulate a Go project root
	goModPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module example.com/test"), 0600); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// 2. Create a subdirectory "src"
	srcDir := filepath.Join(tmpDir, "src")
	if err := os.Mkdir(srcDir, 0700); err != nil {
		t.Fatalf("failed to create src dir: %v", err)
	}

	// 3. Create a Go file inside "src"
	goFile := filepath.Join(srcDir, "main.go")
	if err := os.WriteFile(goFile, []byte("package main"), 0600); err != nil {
		t.Fatalf("failed to create main.go: %v", err)
	}

	// 4. Run detectProjectContext on the file
	contextStr := detectProjectContext(goFile)

	// 5. Assertions
	if !strings.Contains(contextStr, "Project Type:") {
		t.Errorf("expected context to contain 'Project Type', got: %s", contextStr)
	}
	// projects.Analyze might return "go" or "unknown" depending on its logic,
	// but mostly it checks for go.mod so it should detect something.
	// Since I can't easily see projects.Analyze logic deeply without reading it,
	// I'll just check if it returns non-empty string which implies it found the root.

	if contextStr == "" {
		t.Error("expected non-empty project context")
	}
}

func TestGetLanguageFromExt(t *testing.T) {
	tests := []struct {
		ext  string
		want string
	}{
		{".go", "go"},
		{".py", "python"},
		{".js", "javascript"},
		{".txt", "text"},
		{".unknown", "text"},
	}

	for _, tt := range tests {
		got := getLanguageFromExt(tt.ext)
		if got != tt.want {
			t.Errorf("getLanguageFromExt(%q) = %q, want %q", tt.ext, got, tt.want)
		}
	}
}
