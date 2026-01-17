package workflow

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// MockVault implements the Vault interface for testing
type MockVault struct {
	secrets map[string]string
	unlocked bool
}

func (m *MockVault) Get(key string) (string, error) {
	if val, ok := m.secrets[key]; ok {
		return val, nil
	}
	return "", errors.New("secret not found")
}

func (m *MockVault) IsUnlocked() bool {
	return m.unlocked
}

func TestEngine_ExpandEnv(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		env      map[string]string
		secrets  map[string]string
		unlocked bool
		want     string
	}{
		{
			name:  "simple env var",
			input: "Hello $NAME",
			env:   map[string]string{"NAME": "World"},
			want:  "Hello World",
		},
		{
			name:  "bracket env var",
			input: "Hello ${NAME}",
			env:   map[string]string{"NAME": "World"},
			want:  "Hello World",
		},
		{
			name:  "expression syntax env var",
			input: "Hello ${{ NAME }}",
			env:   map[string]string{"NAME": "World"},
			want:  "Hello World",
		},
		{
			name:  "expression syntax with env prefix",
			input: "Hello ${{ env.NAME }}",
			env:   map[string]string{"NAME": "World"},
			want:  "Hello World",
		},
		{
			name:     "secret replacement",
			input:    "Token: ${{ secrets.API_KEY }}",
			secrets:  map[string]string{"API_KEY": "12345"},
			unlocked: true,
			want:     "Token: 12345",
		},
		{
			name:     "secret replacement locked",
			input:    "Token: ${{ secrets.API_KEY }}",
			secrets:  map[string]string{"API_KEY": "12345"},
			unlocked: false,
			want:     "Token: ${{ secrets.API_KEY }}",
		},
		{
			name:     "missing secret",
			input:    "Token: ${{ secrets.MISSING }}",
			secrets:  map[string]string{"API_KEY": "12345"},
			unlocked: true,
			want:     "Token: ${{ secrets.MISSING }}",
		},
		{
			name:  "multiple replacements",
			input: "$GREETING ${{ env.NAME }}, your token is ${{ secrets.TOKEN }}",
			env:   map[string]string{"GREETING": "Hi", "NAME": "User"},
			secrets: map[string]string{"TOKEN": "secret"},
			unlocked: true,
			want:  "Hi User, your token is secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := New(t.TempDir())
			engine.Env = tt.env
			engine.Vault = &MockVault{secrets: tt.secrets, unlocked: tt.unlocked}

			got := engine.expandEnv(tt.input, tt.env)
			if got != tt.want {
				t.Errorf("expandEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEngine_Execute(t *testing.T) {
	// Only run simple echo tests that work on both Windows and Unix
	// or use conditional checks if needed. echo works on both (mostly).

	tests := []struct {
		name     string
		workflow *Workflow
		want     bool
	}{
		{
			name: "simple success",
			workflow: &Workflow{
				Name: "test-wf",
				Steps: []Step{
					{
						Name: "Step 1",
						Run:  "echo hello",
					},
				},
			},
			want: true,
		},
		{
			name: "simple failure",
			workflow: &Workflow{
				Name: "fail-wf",
				Steps: []Step{
					{
						Name: "Fail Step",
						Run:  "exit 1",
					},
				},
			},
			want: false,
		},
		{
			name: "continue on error",
			workflow: &Workflow{
				Name: "continue-wf",
				Steps: []Step{
					{
						Name:     "Fail Step",
						Run:      "exit 1",
						Continue: true,
					},
					{
						Name: "Next Step",
						Run:  "echo recovered",
					},
				},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := New(t.TempDir())
			result := engine.Execute(tt.workflow)

			if result.Success != tt.want {
				t.Errorf("Execute() success = %v, want %v", result.Success, tt.want)
			}

			if len(result.Steps) != len(tt.workflow.Steps) {
				t.Errorf("Execute() steps executed = %d, want %d", len(result.Steps), len(tt.workflow.Steps))
			}
		})
	}
}

func TestEngine_Load_Save_Delete(t *testing.T) {
	tmpDir := t.TempDir()
	engine := New(tmpDir)

	wf := &Workflow{
		Name: "my-workflow",
		Steps: []Step{
			{Name: "Init", Run: "echo init"},
		},
	}

	// Test Save
	if err := engine.Save(wf); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file existence
	path := filepath.Join(tmpDir, "my-workflow.yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("Save() did not create file at %s", path)
	}

	// Test Load
	loaded, err := engine.Load("my-workflow")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.Name != wf.Name {
		t.Errorf("Load() name = %q, want %q", loaded.Name, wf.Name)
	}
	if len(loaded.Steps) != 1 {
		t.Errorf("Load() steps = %d, want 1", len(loaded.Steps))
	}

	// Test List
	list, err := engine.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 1 || list[0] != "my-workflow" {
		t.Errorf("List() = %v, want ['my-workflow']", list)
	}

	// Test Delete
	if err := engine.Delete("my-workflow"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("Delete() did not remove file")
	}
}
