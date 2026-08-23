package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestBug02_ConstructPersistsPublishableStatus(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "status.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	svc := service.New(db)
	g, err := svc.CreateGrammar("status-check", "S")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.AddTerminal(g.ID, model.TerminalDecl{Name: "a"}); err != nil {
		t.Fatalf("terminal: %v", err)
	}
	if _, err := svc.AddProduction(g.ID, model.Production{LHS: "S", RHS: []model.Symbol{model.NewTerminal("a")}}); err != nil {
		t.Fatalf("production: %v", err)
	}

	rec := httptest.NewRecorder()
	body := bytes.NewBufferString(`{}`)
	New(svc).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/grammars/1/construct", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("construct status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Grammar model.Grammar `json:"grammar"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Grammar.Status != model.GrammarPublishable {
		t.Fatalf("construct returned status %q, want %q", response.Grammar.Status, model.GrammarPublishable)
	}
	loaded, err := svc.GetGrammar(g.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if loaded.Status != model.GrammarPublishable {
		t.Fatalf("persisted status %q, want %q", loaded.Status, model.GrammarPublishable)
	}
}
