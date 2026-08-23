package counterexample

import (
	"testing"

	"task194-syntaxconflict/internal/automaton"
	"task194-syntaxconflict/internal/model"
)

func TestShortestPathSearch(t *testing.T) {
	// 简单文法 S -> a S | b，含归约状态 S -> b.（经 b 可达）
	prods := []model.Production{
		{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a"), model.NewNonTerminal("S")}},
		{LHS: "S", RHS: []model.Symbol{model.NewTerminal("b")}},
	}
	aug, all := automaton.BuildAugmented("S", prods)
	m := automaton.Build(aug, all)
	// 目标：包含 S -> b. 归约项的状态（只能经终结符 b 到达）
	targetState := -1
	for sid, items := range m.States {
		for _, it := range items.Items {
			if it.Production.LHS == "S" && len(it.Production.RHS) == 1 &&
				it.Production.RHS[0].Name == "b" && it.Dot == 1 {
				targetState = sid
			}
		}
	}
	if targetState < 0 {
		t.Fatal("target state S->b. not found")
	}
	searcher := NewSearcher(m)
	target := map[int]bool{targetState: true}
	f := NewFrontier(0, NewSearchBudget())
	res := searcher.Search(f, target)
	if !res.Found {
		t.Fatal("expected to find target state")
	}
	if len(res.Tokens) == 0 {
		t.Fatal("expected non-empty token sequence")
	}
	// BFS 应返回最短：单符号 b
	if res.Depth != 1 {
		t.Fatalf("expected depth 1 shortest path, got %d (tokens=%v)", res.Depth, res.Tokens)
	}
	if !res.IsOptimal {
		t.Fatal("BFS result must be optimal")
	}
}

func TestBudgetExhaustion(t *testing.T) {
	prods := []model.Production{
		{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a"), model.NewNonTerminal("S")}},
		{LHS: "S", RHS: []model.Symbol{model.NewTerminal("b")}},
	}
	aug, all := automaton.BuildAugmented("S", prods)
	m := automaton.Build(aug, all)
	// 预算为 1：只能访问初始状态
	budget := NewSearchBudget()
	budget.MaxStates = 1
	f := NewFrontier(0, budget)
	searcher := NewSearcher(m)
	res := searcher.Search(f, map[int]bool{1: true})
	if res.Found {
		t.Fatal("budget 1 must not find state 1")
	}
	if res.Exhaustive {
		t.Fatal("budget exhaustion must not be exhaustive")
	}
	// 前沿应保留可恢复
	if len(f.Nodes) == 0 {
		t.Fatal("frontier must persist remaining nodes for resume")
	}
}

func TestTokensText(t *testing.T) {
	got := TokensText([]string{"a", "b", "c"})
	if got != "a b c" {
		t.Fatalf("unexpected text: %s", got)
	}
}
