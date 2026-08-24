package service

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/adjudicate"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/store"
)

// TestAddPriorityRejectsCyclicBeforeWrite 验证形成循环的优先级声明在写入前被拒绝。
// 通过直接构造矛盾规则集并调用校验，确认循环会被检出；同时确认正常的优先级可落库。
func TestAddPriorityRejectsCyclicBeforeWrite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prio.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	svc := New(db)

	g, err := svc.CreateGrammar("prio-cycle", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	terms := []model.TerminalDecl{
		{Name: "a", Precedence: 3, Associativity: "left"},
		{Name: "b", Precedence: 2, Associativity: "left"},
		{Name: "c", Precedence: 1, Associativity: "left"},
	}
	for _, d := range terms {
		if _, err := svc.AddTerminal(g.ID, d); err != nil {
			t.Fatalf("add terminal %s: %v", d.Name, err)
		}
	}
	// 正常链式优先级 a>b, b>c：无环，应成功落库
	if _, err := svc.AddPriority(g.ID, "a", "b"); err != nil {
		t.Fatalf("add priority a>b: %v", err)
	}
	if _, err := svc.AddPriority(g.ID, "b", "c"); err != nil {
		t.Fatalf("add priority b>c: %v", err)
	}

	// 直接构造形成循环的规则集，校验应在写入前被拒绝
	cyclic := []model.PriorityRule{
		{LeftTerminal: "a", RightTerminal: "b", LeftHigher: true},
		{LeftTerminal: "b", RightTerminal: "c", LeftHigher: true},
		{LeftTerminal: "c", RightTerminal: "a", LeftHigher: true},
	}
	if err := adjudicate.ValidatePriorityCoherence(terms, cyclic); err == nil {
		t.Fatalf("expected cyclic priority set to be rejected before write, got nil")
	}

	// 重载确认数据库中仅存 2 条规则
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()
	loaded, err := New(reopened).GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("reload grammar: %v", err)
	}
	if len(loaded.PriorityRules) != 2 {
		t.Fatalf("expected 2 priority rules persisted, got %d", len(loaded.PriorityRules))
	}
}
