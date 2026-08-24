package service

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/store"
)

// TestGrammarAndProductionsSurviveDatabaseReopen 验证语法与产生式在数据库重开后可恢复。
func TestGrammarAndProductionsSurviveDatabaseReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "restart.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open initial database: %v", err)
	}
	svc := New(db)
	grammar, err := svc.CreateGrammar("restart-check", "S")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	if _, err := svc.AddTerminal(grammar.ID, model.TerminalDecl{Name: "a"}); err != nil {
		t.Fatalf("add terminal: %v", err)
	}
	if _, err := svc.AddProduction(grammar.ID, model.Production{
		LHS: "S",
		RHS: []model.Symbol{model.NewTerminal("a")},
	}); err != nil {
		t.Fatalf("add production: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	loaded, err := New(reopened).GetGrammar(grammar.ID)
	if err != nil {
		t.Fatalf("load grammar after reopen: %v", err)
	}
	if loaded.Name != "restart-check" || len(loaded.Terminals) != 1 || len(loaded.Productions) != 1 {
		t.Fatalf("persisted grammar incomplete after reopen: %+v", loaded)
	}
	if loaded.Productions[0].RHS[0].Name != "a" {
		t.Fatalf("persisted production mismatch: %+v", loaded.Productions[0])
	}
}

// TestLRStatesSurviveDatabaseReopen 验证构造出的 LR 状态项与转移在数据库重开后仍可查询且完整恢复。
// 覆盖三个回归点：
//   - SaveLRState 必须真正写入（曾被首行 `return nil` 短路）。
//   - Construct 必须持久化每个状态（曾被 `if false` 包裹跳过）。
//   - ListStates/GetState 必须返回真实数据。
func TestLRStatesSurviveDatabaseReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "lrstates.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	svc := New(db)

	g, err := svc.CreateGrammar("expr-lang", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	for _, tdecl := range []model.TerminalDecl{
		{Name: "num"},
		{Name: "+", Precedence: 1, Associativity: "left"},
		{Name: "*", Precedence: 2, Associativity: "left"},
		{Name: "(", Associativity: "nonassoc"},
		{Name: ")", Associativity: "nonassoc"},
	} {
		if _, err := svc.AddTerminal(g.ID, tdecl); err != nil {
			t.Fatalf("add terminal %s: %v", tdecl.Name, err)
		}
	}
	for _, p := range []struct {
		lhs string
		rhs []string
	}{
		{"E", []string{"E", "T:+", "E"}},
		{"E", []string{"E", "T:*", "E"}},
		{"E", []string{"T:(", "E", "T:)"}},
		{"E", []string{"T:num"}},
	} {
		var rhs []model.Symbol
		for _, sym := range p.rhs {
			if len(sym) > 1 && sym[0:2] == "T:" {
				rhs = append(rhs, model.NewTerminal(sym[2:]))
			} else {
				rhs = append(rhs, model.NewNonTerminal(sym))
			}
		}
		if _, err := svc.AddProduction(g.ID, model.Production{LHS: p.lhs, RHS: rhs}); err != nil {
			t.Fatalf("add production %s: %v", p.lhs, err)
		}
	}

	res, err := svc.Construct(g.ID)
	if err != nil {
		t.Fatalf("construct: %v", err)
	}
	if res.StateCount == 0 {
		t.Fatal("expected non-empty automaton")
	}
	// 在写入端立刻校验：接口必须能查回刚构造出的状态集合。
	states, err := svc.ListStates(g.ID)
	if err != nil {
		t.Fatalf("list states (pre-close): %v", err)
	}
	if len(states) != res.StateCount {
		t.Fatalf("states returned=%d, expected=%d (persisted mismatch)", len(states), res.StateCount)
	}
	// 单状态查询：状态 0 必须含项，且项必须带产生式 ID 与点位置。
	st0, err := svc.GetState(g.ID, 0)
	if err != nil {
		t.Fatalf("get state 0 (pre-close): %v", err)
	}
	if len(st0.Items) == 0 {
		t.Fatal("state 0 has no items")
	}
	for _, it := range st0.Items {
		if it.ProductionID == 0 {
			t.Fatalf("state item has zero production id: %+v", it)
		}
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rsvc := New(reopened)

	// 重启后状态集合必须原样恢复，且可通过同一接口查询。
	restored, err := rsvc.ListStates(g.ID)
	if err != nil {
		t.Fatalf("list states after reopen: %v", err)
	}
	if len(restored) != res.StateCount {
		t.Fatalf("states after reopen=%d, expected=%d (persistence lost)", len(restored), res.StateCount)
	}
	if len(restored) != len(states) {
		t.Fatalf("state count mismatch pre/post restart: %d vs %d", len(states), len(restored))
	}
	// 比对项与转移逐字段一致。
	for i := range states {
		if states[i].ID != restored[i].ID {
			t.Fatalf("state id mismatch at %d: %d vs %d", i, states[i].ID, restored[i].ID)
		}
		if len(states[i].Items) != len(restored[i].Items) {
			t.Fatalf("item count mismatch for state %d", states[i].ID)
		}
		for j := range states[i].Items {
			if !lrItemEqual(states[i].Items[j], restored[i].Items[j]) {
				t.Fatalf("item mismatch state %d item %d: %+v vs %+v",
					states[i].ID, j, states[i].Items[j], restored[i].Items[j])
			}
		}
		if len(states[i].Transitions) != len(restored[i].Transitions) {
			t.Fatalf("transition count mismatch for state %d", states[i].ID)
		}
		for j := range states[i].Transitions {
			if states[i].Transitions[j] != restored[i].Transitions[j] {
				t.Fatalf("transition mismatch state %d trans %d: %+v vs %+v",
					states[i].ID, j, states[i].Transitions[j], restored[i].Transitions[j])
			}
		}
	}
	// 单状态查询在重启后同样可用。
	if _, err := rsvc.GetState(g.ID, 0); err != nil {
		t.Fatalf("get state 0 after reopen: %v", err)
	}
}

// lrItemEqual 逐字段比较两个 LR 项（Lookaheads 是切片，无法直接用 ==）。
func lrItemEqual(a, b model.LRItem) bool {
	if a.ProductionID != b.ProductionID || a.Dot != b.Dot {
		return false
	}
	if len(a.Lookaheads) != len(b.Lookaheads) {
		return false
	}
	for i := range a.Lookaheads {
		if a.Lookaheads[i] != b.Lookaheads[i] {
			return false
		}
	}
	return true
}
