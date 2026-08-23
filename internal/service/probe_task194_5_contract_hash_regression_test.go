package service_test

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/contract"
	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestBug05_PublishedContractKeepsSnapshotHash(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "syntaxconflict.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(db)
	g, err := svc.CreateGrammar("hash-check", "S")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTerminal(g.ID, model.TerminalDecl{Name: "a", Precedence: 1, Associativity: "left"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddProduction(g.ID, model.Production{
		LHS: "S",
		RHS: []model.Symbol{model.NewTerminal("a")},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Construct(g.ID); err != nil {
		t.Fatal(err)
	}
	pc, err := svc.PublishContract(g.ID, "hash-contract")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := contract.DeserializeSnapshot(pc.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	wantHash := grammar.ComputeHash(grammar.CanonicalText(snap.Terminals, snap.PriorityRules, snap.Productions))
	if pc.SnapshotHash != wantHash {
		t.Fatalf("published contract hash mismatch: got %q want %q", pc.SnapshotHash, wantHash)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reloaded, err := db.GetContract(pc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.SnapshotHash != wantHash {
		t.Fatalf("reloaded contract hash mismatch: got %q want %q", reloaded.SnapshotHash, wantHash)
	}
}
