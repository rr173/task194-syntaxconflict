package model

import (
	"errors"
	"fmt"
	"testing"
)

func TestCodeOfDirect(t *testing.T) {
	if got := CodeOf(NewNotFound("grammar 7")); got != ErrNotFound {
		t.Fatalf("direct not_found: got %q, want %q", got, ErrNotFound)
	}
	if got := CodeOf(NewValidation("bad input")); got != ErrValidation {
		t.Fatalf("direct validation: got %q, want %q", got, ErrValidation)
	}
	if got := CodeOf(errors.New("plain")); got != "" {
		t.Fatalf("plain error: got %q, want empty", got)
	}
	if got := CodeOf(nil); got != "" {
		t.Fatalf("nil error: got %q, want empty", got)
	}
}

// TestCodeOfWrapped reproduces the bug: a not_found error wrapped by
// fmt.Errorf("...: %w", err) in the store layer must still resolve to
// ErrNotFound (and thus 404) rather than being treated as unknown (500).
func TestCodeOfWrapped(t *testing.T) {
	wrapped := fmt.Errorf("lookup grammar: %w", NewNotFound("grammar 99999"))
	if got := CodeOf(wrapped); got != ErrNotFound {
		t.Fatalf("wrapped not_found: got %q, want %q", got, ErrNotFound)
	}
	doubleWrapped := fmt.Errorf("service: %w", wrapped)
	if got := CodeOf(doubleWrapped); got != ErrNotFound {
		t.Fatalf("double-wrapped not_found: got %q, want %q", got, ErrNotFound)
	}
	if got := CodeOf(fmt.Errorf("insert: %w", NewConflictState("busy"))); got != ErrConflictState {
		t.Fatalf("wrapped conflict_state: got %q, want %q", got, ErrConflictState)
	}
}
