package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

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
