package adjudicate

import (
	"testing"

	"task194-syntaxconflict/internal/model"
)

func terms(names ...string) []model.TerminalDecl {
	var out []model.TerminalDecl
	for i, n := range names {
		out = append(out, model.TerminalDecl{Name: n, Precedence: i + 1})
	}
	return out
}

func TestValidatePriorityCoherence_Acyclic(t *testing.T) {
	// a > b > c：链式无环，应通过
	rules := []model.PriorityRule{
		{LeftTerminal: "a", RightTerminal: "b", LeftHigher: true},
		{LeftTerminal: "b", RightTerminal: "c", LeftHigher: true},
	}
	if err := ValidatePriorityCoherence(terms("a", "b", "c"), rules); err != nil {
		t.Fatalf("expected no error for acyclic priorities, got %v", err)
	}
}

func TestValidatePriorityCoherence_Cycle(t *testing.T) {
	// a > b > c > a：形成循环，应被拒绝
	rules := []model.PriorityRule{
		{LeftTerminal: "a", RightTerminal: "b", LeftHigher: true},
		{LeftTerminal: "b", RightTerminal: "c", LeftHigher: true},
		{LeftTerminal: "c", RightTerminal: "a", LeftHigher: true},
	}
	err := ValidatePriorityCoherence(terms("a", "b", "c"), rules)
	if err == nil {
		t.Fatalf("expected cycle error, got nil")
	}
	if model.CodeOf(err) != model.ErrValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestValidatePriorityCoherence_ContradictoryPair(t *testing.T) {
	// 同一对终结符相互矛盾：a > b 与 b > a
	rules := []model.PriorityRule{
		{LeftTerminal: "a", RightTerminal: "b", LeftHigher: true},
		{LeftTerminal: "b", RightTerminal: "a", LeftHigher: true},
	}
	err := ValidatePriorityCoherence(terms("a", "b"), rules)
	if err == nil {
		t.Fatalf("expected contradiction error, got nil")
	}
}
