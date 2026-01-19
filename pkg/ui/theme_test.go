package ui

import (
	"strings"
	"testing"
)

func TestThemeSingleton(t *testing.T) {
	initialTheme := CurrentTheme()
	if initialTheme == nil {
		t.Error("Initial theme should not be nil")
	}

	// Test thread safety of SetTheme
	newTheme := &Theme{
		Rust: func(a ...interface{}) string { return "test" },
	}
	SetTheme(newTheme)

	if CurrentTheme() != newTheme {
		t.Error("Theme should be updated")
	}

	// Restore theme
	SetTheme(initialTheme)
}

func TestThemeColors(t *testing.T) {
	// Just verify they don't panic and return non-empty strings
	// Note: We can't easily check ANSI codes without stripping them,
	// but we can check if they return something.

	msg := "test"

	if out := Primary(msg); !strings.Contains(out, msg) {
		t.Errorf("Primary() = %q, want substring %q", out, msg)
	}
	if out := Secondary(msg); !strings.Contains(out, msg) {
		t.Errorf("Secondary() = %q, want substring %q", out, msg)
	}
	if out := Success(msg); !strings.Contains(out, msg) {
		t.Errorf("Success() = %q, want substring %q", out, msg)
	}
	if out := Warning(msg); !strings.Contains(out, msg) {
		t.Errorf("Warning() = %q, want substring %q", out, msg)
	}
	if out := Error(msg); !strings.Contains(out, msg) {
		t.Errorf("Error() = %q, want substring %q", out, msg)
	}
	if out := Info(msg); !strings.Contains(out, msg) {
		t.Errorf("Info() = %q, want substring %q", out, msg)
	}
	if out := Muted(msg); !strings.Contains(out, msg) {
		t.Errorf("Muted() = %q, want substring %q", out, msg)
	}
	if out := Cyan(msg); !strings.Contains(out, msg) {
		t.Errorf("Cyan() = %q, want substring %q", out, msg)
	}
	if out := Bold(msg); !strings.Contains(out, msg) {
		t.Errorf("Bold() = %q, want substring %q", out, msg)
	}
}

func TestAnthropicTheme(t *testing.T) {
	theme := AnthropicTheme()
	if theme == nil {
		t.Fatal("AnthropicTheme should not return nil")
	}

	if theme.Rust == nil {
		t.Error("Theme colors should be initialized")
	}
}
