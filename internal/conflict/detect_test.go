package conflict

import (
	"testing"

	"task194-syntaxconflict/internal/automaton"
	"task194-syntaxconflict/internal/model"
)

// ambiguousExpr 返回经典二义表达式文法。
func ambiguousExpr() ([]model.Production, map[string]model.TerminalDecl) {
	prods := []model.Production{
		{ID: 1, LHS: "E", RHS: []model.Symbol{model.NewNonTerminal("E"), model.NewTerminal("+"), model.NewNonTerminal("E")}},
		{ID: 2, LHS: "E", RHS: []model.Symbol{model.NewNonTerminal("E"), model.NewTerminal("*"), model.NewNonTerminal("E")}},
		{ID: 3, LHS: "E", RHS: []model.Symbol{model.NewTerminal("num")}},
	}
	terms := map[string]model.TerminalDecl{
		"+":   {Name: "+", Precedence: 1, Associativity: "left"},
		"*":   {Name: "*", Precedence: 2, Associativity: "left"},
		"num": {Name: "num", Precedence: 0, Associativity: "left"},
	}
	return prods, terms
}

func TestDetectShiftReduce(t *testing.T) {
	prods, _ := ambiguousExpr()
	aug, all := automaton.BuildAugmented("E", prods)
	ff := automaton.NewFirstFollow(all, "E", map[string]bool{"+": true, "*": true, "num": true})
	m := automaton.Build(aug, all)
	det := NewDetector(m, ff, all)
	cs := det.Detect()
	found := false
	for _, c := range cs {
		if c.Kind == model.ConflictShiftReduce {
			found = true
		}
	}
	if !found {
		t.Fatal("expected shift/reduce conflicts in ambiguous expression grammar")
	}
}

func TestResolveWithPriority(t *testing.T) {
	prods, terms := ambiguousExpr()
	// 制造一个冲突候选：状态里 E -> E . + E 移进 +，同时 E -> E . 归约
	c := Candidate{
		StateID:       0,
		Kind:          model.ConflictShiftReduce,
		OnSymbol:      "+",
		ReduceProdIDs: []int64{1}, // E -> E + E
	}
	// reduce 产生式右部最右终结符是 +（优先级 1），shift 终结符 + 优先级 1 相等，left -> reduce
	resolved, note := ResolveWithPriority(c, prods, terms)
	if !resolved {
		t.Fatalf("equal precedence with left-assoc should resolve by reduce, got: %s", note)
	}
	// shift * 优先级 2 > reduce + 优先级 1 -> shift wins
	c2 := Candidate{
		StateID:       0,
		Kind:          model.ConflictShiftReduce,
		OnSymbol:      "*",
		ReduceProdIDs: []int64{1},
	}
	resolved2, _ := ResolveWithPriority(c2, prods, terms)
	if !resolved2 {
		t.Fatal("shift * should win by higher precedence")
	}
}

func TestReduceReduceKept(t *testing.T) {
	prods, terms := ambiguousExpr()
	c := Candidate{
		StateID:       0,
		Kind:          model.ConflictReduceReduce,
		OnSymbol:      "num",
		ReduceProdIDs: []int64{1, 2},
	}
	resolved, note := ResolveWithPriority(c, prods, terms)
	if resolved {
		t.Fatalf("reduce/reduce must not be resolved by precedence: %s", note)
	}
}
