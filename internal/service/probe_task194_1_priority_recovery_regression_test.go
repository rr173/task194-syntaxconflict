package service

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/store"
)

func TestBug01_PriorityRuleSurvivesHashAndRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "priority.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	svc := New(db)
	g, err := svc.CreateGrammar("priority-recovery", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	for _, terminal := range []model.TerminalDecl{
		{Name: "+", Precedence: 1, Associativity: "left"},
		{Name: "*", Precedence: 2, Associativity: "left"},
	} {
		if _, err := svc.AddTerminal(g.ID, terminal); err != nil {
			t.Fatalf("add terminal %q: %v", terminal.Name, err)
		}
	}
	if _, err := svc.AddPriority(g.ID, "*", "+"); err != nil {
		t.Fatalf("add priority: %v", err)
	}
	withPriority, err := svc.GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("read after priority: %v", err)
	}
	if withPriority.Hash == g.Hash {
		t.Fatalf("priority update did not change grammar hash: before=%s after=%s", g.Hash, withPriority.Hash)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	loaded, err := New(reopened).GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("read after reopen: %v", err)
	}
	if len(loaded.PriorityRules) != 1 || loaded.PriorityRules[0].LeftTerminal != "*" || loaded.PriorityRules[0].RightTerminal != "+" {
		t.Fatalf("priority rule was not preserved: %+v", loaded.PriorityRules)
	}
	expectedHash := grammar.ComputeHash(grammar.CanonicalText(loaded.Terminals, loaded.PriorityRules, loaded.Productions))
	if loaded.Hash != expectedHash {
		t.Fatalf("persisted hash mismatch: stored=%s expected=%s", loaded.Hash, expectedHash)
	}
}
