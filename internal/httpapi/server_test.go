package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestGrammarRoutesUseLiveHTTPMux(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	handler := New(service.New(db)).Handler()
	create := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/grammars", bytes.NewBufferString(`{"name":"expr","start_symbol":"E"}`))
	request.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(create, request)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", create.Code, create.Body.String())
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("create response did not contain a grammar id")
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/grammars", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", list.Code, list.Body.String())
	}
	var grammars []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &grammars); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(grammars) != 1 || grammars[0].ID != created.ID {
		t.Fatalf("unexpected list response: %+v", grammars)
	}
}

// TestListStatesReturnsPersistedStates 验证 GET /api/grammars/{id}/states 返回构造后持久化的状态集合。
// 覆盖回归点：该 handler 曾在返回前以 `states = nil` 抹掉结果，导致接口始终返回空数组。
func TestListStatesReturnsPersistedStates(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "states.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	svc := service.New(db)
	handler := New(svc).Handler()

	g, err := svc.CreateGrammar("expr", "E")
	if err != nil {
		t.Fatalf("create grammar: %v", err)
	}
	for _, name := range []string{"num", "+", "*", "(", ")"} {
		if _, err := svc.AddTerminal(g.ID, model.TerminalDecl{Name: name}); err != nil {
			t.Fatalf("add terminal %s: %v", name, err)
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
	if _, err := svc.Construct(g.ID); err != nil {
		t.Fatalf("construct: %v", err)
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet,
		"/api/grammars/"+strconv.FormatInt(g.ID, 10)+"/states", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list states status = %d, body = %s", list.Code, list.Body.String())
	}
	var states []model.LRState
	if err := json.Unmarshal(list.Body.Bytes(), &states); err != nil {
		t.Fatalf("decode states response: %v", err)
	}
	if len(states) == 0 {
		t.Fatalf("expected persisted states, got empty list (handler dropped results)")
	}

	// 单状态查询接口同样必须返回带项的真实状态。
	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet,
		"/api/grammars/"+strconv.FormatInt(g.ID, 10)+"/states/0", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("get state 0 status = %d, body = %s", get.Code, get.Body.String())
	}
	var st model.LRState
	if err := json.Unmarshal(get.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode state response: %v", err)
	}
	if len(st.Items) == 0 {
		t.Fatalf("state 0 has no items: %s", get.Body.String())
	}
}
