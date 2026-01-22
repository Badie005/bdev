package workflow

import (
	"os"
	"testing"
)

type mockVault struct {
	secrets map[string]string
	locked  bool
}

func (m *mockVault) Get(key string) (string, error) {
	if val, ok := m.secrets[key]; ok {
		return val, nil
	}
	return "", os.ErrNotExist
}

func (m *mockVault) IsUnlocked() bool {
	return !m.locked
}

func TestExpandEnv(t *testing.T) {
	vault := &mockVault{
		secrets: map[string]string{
			"API_KEY": "secret_123",
		},
	}

	engine := &Engine{
		Vault: vault,
	}

	env := map[string]string{
		"USER": "testuser",
	}

	tests := []struct {
		name     string
		input    string
		want     string
		env      map[string]string
		setupEnv func() func()
	}{
		{
			name:  "plain string",
			input: "hello world",
			want:  "hello world",
		},
		{
			name:  "env var substitution",
			input: "hello ${{ env.USER }}",
			want:  "hello testuser",
			env:   env,
		},
		{
			name:  "secret substitution",
			input: "key is ${{ secrets.API_KEY }}",
			want:  "key is secret_123",
		},
		{
			name:  "missing secret",
			input: "key is ${{ secrets.MISSING }}",
			want:  "key is ${{ secrets.MISSING }}",
		},
		{
			name:  "mixed substitution",
			input: "${{ env.USER }} has ${{ secrets.API_KEY }}",
			want:  "testuser has secret_123",
			env:   env,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := engine.expandEnv(tt.input, tt.env)
			if got != tt.want {
				t.Errorf("expandEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExpandSecrets(t *testing.T) {
	vault := &mockVault{
		secrets: map[string]string{
			"API_KEY": "secret_123",
		},
	}

	engine := &Engine{
		Vault: vault,
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no secrets",
			input: "hello world",
			want:  "hello world",
		},
		{
			name:  "valid secret",
			input: "${{ secrets.API_KEY }}",
			want:  "secret_123",
		},
		{
			name:  "multiple secrets",
			input: "${{ secrets.API_KEY }} and ${{ secrets.API_KEY }}",
			want:  "secret_123 and secret_123",
		},
		{
			name:  "locked vault",
			input: "${{ secrets.API_KEY }}",
			want:  "${{ secrets.API_KEY }}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "locked vault" {
				engine.Vault.(*mockVault).locked = true
				defer func() { engine.Vault.(*mockVault).locked = false }()
			}
			got := engine.expandSecrets(tt.input)
			if got != tt.want {
				t.Errorf("expandSecrets() = %q, want %q", got, tt.want)
			}
		})
	}
}
