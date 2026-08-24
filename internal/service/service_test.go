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

// TestAcceptAmbiguousSurvivesRestart verifies that accepting ambiguity on a
// conflict sets the status to kept_ambiguous, the status is returned by
// GetConflict, and it survives a database reopen.
func TestAcceptAmbiguousSurvivesRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "kept_ambiguous.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open initial database: %v", err)
	}
	svc := New(db)

	g, err := svc.CreateGrammar("ambiguous-expr", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	for _, term := range []model.TerminalDecl{
		{Name: "num", Precedence: 0, Associativity: "left"},
		{Name: "+", Precedence: 0, Associativity: "left"},
		{Name: "*", Precedence: 0, Associativity: "left"},
	} {
		if _, err := svc.AddTerminal(g.ID, term); err != nil {
			t.Fatalf("add terminal %s: %v", term.Name, err)
		}
	}
	prods := []struct {
		lhs string
		rhs []string
	}{
		{"E", []string{"E", "T:+", "E"}},
		{"E", []string{"E", "T:*", "E"}},
		{"E", []string{"T:num"}},
	}
	for _, p := range prods {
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
	if res.Grammar.Status != model.GrammarConflicted || len(res.Conflicts) == 0 {
		t.Fatalf("expected conflicted grammar with conflicts, got status=%s count=%d",
			res.Grammar.Status, len(res.Conflicts))
	}

	conflict := res.Conflicts[0]
	if _, err := svc.ResolveConflict(conflict.ID, model.ResolutionAcceptAmbiguous, "accept the ambiguity"); err != nil {
		t.Fatalf("resolve conflict: %v", err)
	}

	// Status must be persisted and returned by GetConflict.
	loaded, err := svc.GetConflict(conflict.ID)
	if err != nil {
		t.Fatalf("get conflict: %v", err)
	}
	if loaded.Status != model.ConflictKeptAmbiguous {
		t.Fatalf("expected status kept_ambiguous, got %s", loaded.Status)
	}

	// Status must survive a database reopen.
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	reloaded, err := New(reopened).GetConflict(conflict.ID)
	if err != nil {
		t.Fatalf("get conflict after reopen: %v", err)
	}
	if reloaded.Status != model.ConflictKeptAmbiguous {
		t.Fatalf("expected status kept_ambiguous after restart, got %s", reloaded.Status)
	}
}
