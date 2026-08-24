package service

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/store"
)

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

// TestPriorityRulesSurviveDatabaseReopen 锁定 BUG1FIX：优先级规则在更新并重启数据库后
// 必须可恢复，且语法哈希须覆盖优先级声明并与重启后的内容保持一致。
func TestPriorityRulesSurviveDatabaseReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "priority-restart.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open initial database: %v", err)
	}
	svc := New(db)
	g, err := svc.CreateGrammar("prec-lang", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	for _, term := range []model.TerminalDecl{
		{Name: "num", Precedence: 0, Associativity: "left"},
		{Name: "+", Precedence: 1, Associativity: "left"},
		{Name: "*", Precedence: 2, Associativity: "left"},
	} {
		g, err = svc.AddTerminal(g.ID, term)
		if err != nil {
			t.Fatalf("add terminal %s: %v", term.Name, err)
		}
	}
	if _, err := svc.AddProduction(g.ID, model.Production{
		LHS: "E",
		RHS: []model.Symbol{model.NewNonTerminal("E"), model.NewTerminal("+"), model.NewNonTerminal("E")},
	}); err != nil {
		t.Fatalf("add production: %v", err)
	}
	// 记录无优先级时的哈希，用于断言优先级声明确实改变了指纹。
	before, err := svc.GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("reload grammar before priority: %v", err)
	}
	hashWithoutPriority := before.Hash

	// 添加优先级规则并构造（构造会触发 UpdateGrammar），此后哈希须反映优先级声明。
	g, err = svc.AddPriority(g.ID, "*", "+")
	if err != nil {
		t.Fatalf("add priority: %v", err)
	}
	if len(g.PriorityRules) != 1 {
		t.Fatalf("expected 1 priority rule in memory, got %d", len(g.PriorityRules))
	}
	if g.Hash == "" {
		t.Fatalf("expected non-empty hash after adding priority")
	}
	if g.Hash == hashWithoutPriority {
		t.Fatalf("priority declaration did not change grammar hash (both %s)", g.Hash)
	}
	hashWithPriority := g.Hash

	// 构造会触发 UpdateGrammar；此后哈希仍须反映已声明的优先级规则。
	if _, err := svc.Construct(g.ID); err != nil {
		t.Fatalf("construct: %v", err)
	}
	hashAfterConstruct := g.Hash
	if hashAfterConstruct != hashWithPriority {
		t.Fatalf("construct changed hash despite identical content: %s -> %s", hashWithPriority, hashAfterConstruct)
	}
	// 关闭并重开数据库：优先级规则与哈希必须保持一致。
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()
	loaded, err := New(reopened).GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("load grammar after reopen: %v", err)
	}
	if len(loaded.PriorityRules) != 1 {
		t.Fatalf("priority rule did not survive reopen: got %d rules, want 1 (%+v)", len(loaded.PriorityRules), loaded.PriorityRules)
	}
	r := loaded.PriorityRules[0]
	if r.LeftTerminal != "*" || r.RightTerminal != "+" || !r.LeftHigher {
		t.Fatalf("persisted priority rule mismatch: %+v", r)
	}
	if loaded.Hash != hashAfterConstruct {
		t.Fatalf("hash inconsistent across reopen: got %s, want %s", loaded.Hash, hashAfterConstruct)
	}
	// 哈希须与由持久化内容重新计算的指纹一致。
	recanonical := grammar.CanonicalText(loaded.Terminals, loaded.PriorityRules, loaded.Productions)
	if loaded.Hash != grammar.ComputeHash(recanonical) {
		t.Fatalf("hash inconsistent with persisted content: got %s, recomputed %s", loaded.Hash, grammar.ComputeHash(recanonical))
	}
}
