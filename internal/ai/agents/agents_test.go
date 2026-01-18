package agents

import (
	"os"
	"path/filepath"
	"testing"
)

// Mock Client infrastructure would be needed for full integration tests
// For now, we test the helper functions we extracted

func TestGetLanguageFromExt(t *testing.T) {
	tests := []struct {
		ext  string
		want string
	}{
		{".go", "go"},
		{".py", "python"},
		{".js", "javascript"},
		{".unknown", "text"},
	}

	for _, tt := range tests {
		got := getLanguageFromExt(tt.ext)
		if got != tt.want {
			t.Errorf("getLanguageFromExt(%q) = %q, want %q", tt.ext, got, tt.want)
		}
	}
}

func TestFindProjectRoot(t *testing.T) {
	// Create temporary directory structure
	tmpDir := t.TempDir()

	// Create a nested structure: root/subdir/nested
	rootDir := filepath.Join(tmpDir, "root")
	subdir := filepath.Join(rootDir, "subdir")
	nested := filepath.Join(subdir, "nested")

	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}

	// Case 1: No marker
	if got := findProjectRoot(nested); got != "" {
		t.Errorf("findProjectRoot found root in empty dir: %q", got)
	}

	// Case 2: go.mod at root
	if err := os.WriteFile(filepath.Join(rootDir, "go.mod"), []byte("module test"), 0600); err != nil {
		t.Fatal(err)
	}

	// Should find root from nested
	want := rootDir
	got := findProjectRoot(nested)

	// Resolve symlinks for comparison (TempDir often uses symlinks on Mac)
	wantEval, _ := filepath.EvalSymlinks(want)
	gotEval, _ := filepath.EvalSymlinks(got)

	if gotEval != wantEval {
		t.Errorf("findProjectRoot(%q) = %q, want %q", nested, got, want)
	}
}

func TestGetAgent(t *testing.T) {
	tests := []struct {
		name string
		want string // Name of agent, or empty if nil
	}{
		{"reviewer", "reviewer"},
		{"REVIEWER", "reviewer"},
		{"explainer", "explainer"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		agent := GetAgent(tt.name)
		if tt.want == "" {
			if agent != nil {
				t.Errorf("GetAgent(%q) returned agent %s, want nil", tt.name, agent.Name())
			}
		} else {
			if agent == nil {
				t.Errorf("GetAgent(%q) returned nil, want %s", tt.name, tt.want)
			} else if agent.Name() != tt.want {
				t.Errorf("GetAgent(%q) returned %s, want %s", tt.name, agent.Name(), tt.want)
			}
		}
	}
}

func TestReadFileSafe(t *testing.T) {
	tmpDir := t.TempDir()
	smallFile := filepath.Join(tmpDir, "small.txt")

	// Create small file
	if err := os.WriteFile(smallFile, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	// Create large file (simulated check, we don't want to actually write 1MB+ if we can avoid it,
	// but the function checks size. We can verify it works for small files first)

	content, err := readFileSafe(smallFile)
	if err != nil {
		t.Errorf("readFileSafe failed on small file: %v", err)
	}
	if string(content) != "hello" {
		t.Errorf("readFileSafe content mismatch")
	}

	// We can't easily test the large file limit without creating a large file,
	// which might be slow. But the logic is simple: info.Size() > MaxFileSize.
}
