package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestBug06_ConstructedStatesSurviveHTTPAndRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "states.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(service.New(db)).Handler()

	create := httptest.NewRecorder()
	serveJSON(handler, create, http.MethodPost, "/api/grammars", `{"name":"state-check","start_symbol":"S"}`)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var grammar model.Grammar
	if err := json.Unmarshal(create.Body.Bytes(), &grammar); err != nil {
		t.Fatal(err)
	}

	terminal := httptest.NewRecorder()
	serveJSON(handler, terminal, http.MethodPost, "/api/grammars/"+itoaForProbe(grammar.ID)+"/terminals", `{"name":"a"}`)
	if terminal.Code != http.StatusOK {
		t.Fatalf("terminal status=%d body=%s", terminal.Code, terminal.Body.String())
	}
	production := httptest.NewRecorder()
	serveJSON(handler, production, http.MethodPost, "/api/grammars/"+itoaForProbe(grammar.ID)+"/productions", `{"lhs":"S","rhs":["T:a"]}`)
	if production.Code != http.StatusCreated {
		t.Fatalf("production status=%d body=%s", production.Code, production.Body.String())
	}
	construct := httptest.NewRecorder()
	serveJSON(handler, construct, http.MethodPost, "/api/grammars/"+itoaForProbe(grammar.ID)+"/construct", "{}")
	if construct.Code != http.StatusOK {
		t.Fatalf("construct status=%d body=%s", construct.Code, construct.Body.String())
	}

	assertStates := func(h http.Handler, want string) {
		record := httptest.NewRecorder()
		h.ServeHTTP(record, httptest.NewRequest(http.MethodGet, "/api/grammars/"+itoaForProbe(grammar.ID)+"/states", nil))
		if record.Code != http.StatusOK {
			t.Fatalf("%s state status=%d body=%s", want, record.Code, record.Body.String())
		}
		var states []model.LRState
		if err := json.Unmarshal(record.Body.Bytes(), &states); err != nil {
			t.Fatal(err)
		}
		if len(states) == 0 {
			t.Fatalf("%s returned no persisted LR states", want)
		}
	}
	assertStates(handler, "live")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertStates(New(service.New(reopened)).Handler(), "restarted")
}

func serveJSON(h http.Handler, rec *httptest.ResponseRecorder, method, path, body string) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
}

func itoaForProbe(id int64) string {
	return fmt.Sprintf("%d", id)
}
