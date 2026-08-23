package service

import (
	"path/filepath"
	"testing"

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
