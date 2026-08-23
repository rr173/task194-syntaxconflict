package automaton

import (
	"testing"

	"task194-syntaxconflict/internal/model"
)

func TestClosureAndGoto(t *testing.T) {
	prods := []model.Production{
		{LHS: "E", RHS: []model.Symbol{model.NewNonTerminal("E"), model.NewTerminal("+"), model.NewNonTerminal("T")}},
		{LHS: "E", RHS: []model.Symbol{model.NewNonTerminal("T")}},
		{LHS: "T", RHS: []model.Symbol{model.NewNonTerminal("F")}},
		{LHS: "T", RHS: []model.Symbol{model.NewNonTerminal("T"), model.NewTerminal("*"), model.NewNonTerminal("F")}},
		{LHS: "F", RHS: []model.Symbol{model.NewTerminal("num")}},
	}
	aug, all := BuildAugmented("E", prods)
	m := Build(aug, all)
	if len(m.States) < 3 {
		t.Fatalf("expected at least 3 states, got %d", len(m.States))
	}
	// 初始状态包含增广项
	start := m.States[0]
	found := false
	for _, it := range start.Items {
		if it.Production.ID == -1 && it.Dot == 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("augmented item not in start state")
	}
	// 确定性：每个状态每个符号唯一目标
	for i, trans := range m.Transitions {
		seen := map[string]bool{}
		for _, tr := range trans {
			if seen[tr.Symbol.Name] {
				t.Fatalf("state %d has duplicate transition on %s", i, tr.Symbol.Name)
			}
			seen[tr.Symbol.Name] = true
		}
	}
}

func TestFirstFollow(t *testing.T) {
	prods := []model.Production{
		{LHS: "E", RHS: []model.Symbol{model.NewNonTerminal("T"), model.NewNonTerminal("E2")}},
		{LHS: "E2", RHS: []model.Symbol{model.NewTerminal("+"), model.NewNonTerminal("T"), model.NewNonTerminal("E2")}},
		{LHS: "E2", RHS: []model.Symbol{}},
		{LHS: "T", RHS: []model.Symbol{model.NewTerminal("num")}},
	}
	ff := NewFirstFollow(prods, "E", map[string]bool{"+": true, "num": true})
	followE := ff.FollowOf("E")
	if !followE["$"] {
		t.Fatal("FOLLOW(E) must contain $")
	}
	if !ff.IsEpsilonNT("E2") {
		t.Fatal("E2 must be epsilon nonterminal")
	}
}

func TestItemSetEquality(t *testing.T) {
	a := &ItemSet{}
	b := &ItemSet{}
	prod := model.Production{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}}
	a.Add(AugmentedProduction{Production: prod, Dot: 0})
	b.Add(AugmentedProduction{Production: prod, Dot: 0})
	if !a.Equal(b) {
		t.Fatal("identical item sets must be equal")
	}
	b.Add(AugmentedProduction{Production: prod, Dot: 1})
	if a.Equal(b) {
		t.Fatal("different item sets must not be equal")
	}
}
