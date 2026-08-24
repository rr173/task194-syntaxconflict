package adjudicate

import (
	"testing"

	"task194-syntaxconflict/internal/model"
)

func TestBug04_PriorityCycleIsRejected(t *testing.T) {
	rules := []model.PriorityRule{
		{LeftTerminal: "*", RightTerminal: "+", LeftHigher: true},
		{LeftTerminal: "+", RightTerminal: "*", LeftHigher: true},
	}
	if err := ValidatePriorityCoherence(nil, rules); err == nil {
		t.Fatal("expected cyclic priority declaration to be rejected")
	}
}
