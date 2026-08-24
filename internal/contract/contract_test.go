package contract

import (
	"testing"

	"task194-syntaxconflict/internal/model"
)

// TestCompare_Direction 验证 base→target 的方向正确：
// target 相对 base 新增的终结符/产生式出现在 Added* 列表，
// base 独有的出现在 Removed* 列表。
func TestCompare_Direction(t *testing.T) {
	base := Snapshot{
		Name:    "g-base",
		Hash:    "h-base",
		Terminals: []model.TerminalDecl{{Name: "a"}, {Name: "b"}},
		Productions: []model.Production{
			{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}},
		},
	}
	target := Snapshot{
		Name:    "g-target",
		Hash:    "h-target",
		Terminals: []model.TerminalDecl{{Name: "a"}, {Name: "c"}}, // 新增 c，删除 b
		Productions: []model.Production{
			{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}}, // 不变
			{LHS: "S", RHS: []model.Symbol{model.NewTerminal("c")}}, // 新增
			{LHS: "S", RHS: []model.Symbol{model.NewNonTerminal("S")}}, // 新增
		},
	}

	d := Compare(base, target)

	if d.BaseName != "g-base" || d.TargetName != "g-target" {
		t.Fatalf("names swapped: base=%q target=%q", d.BaseName, d.TargetName)
	}
	if d.HashSame {
		t.Fatalf("different hashes must not report hash_same")
	}
	if len(d.AddedTerminals) != 1 || d.AddedTerminals[0] != "c" {
		t.Fatalf("added_terminals = %v, want [c]", d.AddedTerminals)
	}
	if len(d.RemovedTerminals) != 1 || d.RemovedTerminals[0] != "b" {
		t.Fatalf("removed_terminals = %v, want [b]", d.RemovedTerminals)
	}
	// target 新增了两条产生式 S->"c" 与 S->S
	want := map[string]bool{`S->"c"`: false, "S->S": false}
	for _, p := range d.AddedProductions {
		if _, ok := want[p]; !ok {
			t.Fatalf("unexpected added production %q", p)
		}
		want[p] = true
	}
	for p, got := range want {
		if !got {
			t.Fatalf("missing added production %q; got %v", p, d.AddedProductions)
		}
	}
	if len(d.RemovedProductions) != 0 {
		t.Fatalf("removed_productions = %v, want none", d.RemovedProductions)
	}
}

// TestCompare_SameSnapshot 验证同一快照差异为空且 hash_same 为真。
func TestCompare_SameSnapshot(t *testing.T) {
	s := Snapshot{
		Name:      "g",
		Hash:      "h",
		Terminals: []model.TerminalDecl{{Name: "a"}},
		Productions: []model.Production{
			{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}},
		},
	}
	d := Compare(s, s)
	if !d.HashSame {
		t.Fatalf("identical snapshots must report hash_same=true")
	}
	if len(d.AddedTerminals) != 0 || len(d.RemovedTerminals) != 0 {
		t.Fatalf("identical snapshots must have no terminal diffs, got added=%v removed=%v", d.AddedTerminals, d.RemovedTerminals)
	}
	if len(d.AddedProductions) != 0 || len(d.RemovedProductions) != 0 {
		t.Fatalf("identical snapshots must have no production diffs, got added=%v removed=%v", d.AddedProductions, d.RemovedProductions)
	}
}
