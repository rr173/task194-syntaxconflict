package store

import (
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/model"
)

func TestGrammarCRUD(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	g := &model.Grammar{Name: "g1", StartSymbol: "S", Status: model.GrammarDraft, Version: 1}
	if err := db.CreateGrammar(g); err != nil {
		t.Fatalf("create: %v", err)
	}
	if g.ID == 0 {
		t.Fatal("expected generated id")
	}
	loaded, err := db.GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if loaded.Name != "g1" || loaded.StartSymbol != "S" {
		t.Fatalf("mismatch: %+v", loaded)
	}
	// 产生式
	p := model.Production{GrammarID: g.ID, LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}, Index: 0}
	if err := db.CreateProduction(&p); err != nil {
		t.Fatalf("create prod: %v", err)
	}
	prods, err := db.ListProductions(g.ID)
	if err != nil || len(prods) != 1 {
		t.Fatalf("list prods: %v len=%d", err, len(prods))
	}
	// LR 状态
	ls := model.LRState{ID: 0, GrammarID: g.ID, Items: []model.LRItem{{ProductionID: p.ID, Dot: 0}}}
	if err := db.SaveLRState(ls); err != nil {
		t.Fatalf("save state: %v", err)
	}
	states, err := db.ListLRStates(g.ID)
	if err != nil || len(states) != 1 {
		t.Fatalf("list states: %v len=%d", err, len(states))
	}
	// 冲突 + 反例
	c := model.Conflict{GrammarID: g.ID, StateID: 0, Kind: model.ConflictShiftReduce, OnSymbol: "a", ReduceProdIDs: []int64{p.ID}}
	if err := db.CreateConflict(&c); err != nil {
		t.Fatalf("create conflict: %v", err)
	}
	ce := model.Counterexample{ConflictID: c.ID, GrammarID: g.ID, Tokens: []string{"a"}, Depth: 1, IsOptimal: true, IsVerified: true}
	if err := db.CreateCounterexample(&ce); err != nil {
		t.Fatalf("create counterexample: %v", err)
	}
	got, err := db.GetCounterexample(ce.ID)
	if err != nil || !got.IsOptimal || got.Tokens[0] != "a" {
		t.Fatalf("get counterexample: %v %+v", err, got)
	}
	// 契约
	pc := model.ParseContract{GrammarID: g.ID, Name: "c1", Status: model.ContractPublished, Snapshot: "{}", SnapshotHash: "h1"}
	if err := db.CreateContract(&pc); err != nil {
		t.Fatalf("create contract: %v", err)
	}
	contracts, err := db.ListContracts(g.ID)
	if err != nil || len(contracts) != 1 {
		t.Fatalf("list contracts: %v len=%d", err, len(contracts))
	}
}
