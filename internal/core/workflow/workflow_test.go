package workflow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEngine_Load(t *testing.T) {
	// Setup temporary directory
	tempDir := t.TempDir()

	// Create a test workflow file
	wfContent := `
name: test-workflow
description: A test workflow
steps:
  - name: echo
    run: echo hello
`
	err := os.WriteFile(filepath.Join(tempDir, "test-workflow.yaml"), []byte(wfContent), 0600)
	if err != nil {
		t.Fatal(err)
	}

	engine := New(tempDir)

	tests := []struct {
		name    string
		wfName  string
		wantErr bool
	}{
		{
			name:    "Load existing workflow",
			wfName:  "test-workflow",
			wantErr: false,
		},
		{
			name:    "Load non-existent workflow",
			wfName:  "non-existent",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf, err := engine.Load(tt.wfName)
			if (err != nil) != tt.wantErr {
				t.Errorf("Engine.Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && wf.Name != tt.wfName {
				t.Errorf("Engine.Load() wf.Name = %v, want %v", wf.Name, tt.wfName)
			}
		})
	}
}

func TestEngine_Execute(t *testing.T) {
	// Setup temporary directory
	tempDir := t.TempDir()

	engine := New(tempDir)

	tests := []struct {
		name        string
		workflow    *Workflow
		wantSuccess bool
	}{
		{
			name: "Simple success",
			workflow: &Workflow{
				Name: "success-wf",
				Steps: []Step{
					{
						Name: "echo",
						Run:  "echo hello",
					},
				},
			},
			wantSuccess: true,
		},
		{
			name: "Simple failure",
			workflow: &Workflow{
				Name: "fail-wf",
				Steps: []Step{
					{
						Name: "fail",
						Run:  "exit 1",
					},
				},
			},
			wantSuccess: false,
		},
		{
			name: "Continue on error",
			workflow: &Workflow{
				Name: "continue-wf",
				Steps: []Step{
					{
						Name:     "fail but continue",
						Run:      "exit 1",
						Continue: true,
					},
					{
						Name: "success",
						Run:  "echo world",
					},
				},
			},
			wantSuccess: true, // Overall success because failed step had continue_on_error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.Execute(tt.workflow)
			if result.Success != tt.wantSuccess {
				t.Errorf("Engine.Execute() success = %v, want %v", result.Success, tt.wantSuccess)
			}
			if result.Duration < 0 {
				t.Error("Engine.Execute() duration should be positive")
			}
		})
	}
}

func TestEngine_expandEnv(t *testing.T) {
	engine := New("")
	engine.Env["TEST_VAR"] = "world"

	tests := []struct {
		name     string
		input    string
		env      map[string]string
		expected string
	}{
		{
			name:     "Replace $VAR",
			input:    "Hello $TEST_VAR",
			env:      map[string]string{"TEST_VAR": "world"},
			expected: "Hello world",
		},
		{
			name:     "Replace ${VAR}",
			input:    "Hello ${TEST_VAR}",
			env:      map[string]string{"TEST_VAR": "world"},
			expected: "Hello world",
		},
		{
			name:     "Replace ${{ VAR }}",
			input:    "Hello ${{ TEST_VAR }}",
			env:      map[string]string{"TEST_VAR": "world"},
			expected: "Hello world",
		},
		{
			name:     "Replace ${{ env.VAR }}",
			input:    "Hello ${{ env.TEST_VAR }}",
			env:      map[string]string{"TEST_VAR": "world"},
			expected: "Hello world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := engine.expandEnv(tt.input, tt.env)
			if got != tt.expected {
				t.Errorf("expandEnv() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// MockVault implements the vault interface for testing
type MockVault struct {
	secrets map[string]string
	unlocked bool
}

func (m *MockVault) Get(key string) (string, error) {
	if val, ok := m.secrets[key]; ok {
		return val, nil
	}
	return "", os.ErrNotExist
}

func (m *MockVault) IsUnlocked() bool {
	return m.unlocked
}

func TestEngine_expandSecrets(t *testing.T) {
	engine := New("")
	mockVault := &MockVault{
		secrets: map[string]string{
			"API_KEY": "12345",
		},
		unlocked: true,
	}
	engine.Vault = mockVault

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Replace secret",
			input:    "Key is ${{ secrets.API_KEY }}",
			expected: "Key is 12345",
		},
		{
			name:     "Unknown secret",
			input:    "Key is ${{ secrets.UNKNOWN }}",
			expected: "Key is ${{ secrets.UNKNOWN }}",
		},
		{
			name:     "No secrets",
			input:    "Hello world",
			expected: "Hello world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := engine.expandSecrets(tt.input)
			if got != tt.expected {
				t.Errorf("expandSecrets() = %v, want %v", got, tt.expected)
			}
		})
	}
}
