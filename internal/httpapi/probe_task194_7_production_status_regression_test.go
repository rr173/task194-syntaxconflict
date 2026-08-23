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

func TestBug07_UnreachableProductionStatusIsPersisted(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "diagnostic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(service.New(db)).Handler()

	create := httptest.NewRecorder()
	serveBug07JSON(h, create, http.MethodPost, "/api/grammars", `{"name":"diagnostic","start_symbol":"S"}`)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var g model.Grammar
	if err := json.Unmarshal(create.Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("%d", g.ID)

	terminal := httptest.NewRecorder()
	serveBug07JSON(h, terminal, http.MethodPost, "/api/grammars/"+id+"/terminals", `{"name":"a"}`)
	if terminal.Code != http.StatusOK {
		t.Fatalf("terminal status=%d body=%s", terminal.Code, terminal.Body.String())
	}
	for _, body := range []string{
		`{"lhs":"S","rhs":["T:a"]}`,
		`{"lhs":"U","rhs":["T:a"]}`,
	} {
		record := httptest.NewRecorder()
		serveBug07JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/productions", body)
		if record.Code != http.StatusCreated {
			t.Fatalf("production status=%d body=%s", record.Code, record.Body.String())
		}
	}
	construct := httptest.NewRecorder()
	serveBug07JSON(h, construct, http.MethodPost, "/api/grammars/"+id+"/construct", "{}")
	if construct.Code != http.StatusOK {
		t.Fatalf("construct status=%d body=%s", construct.Code, construct.Body.String())
	}

	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/grammars/"+id, nil))
	if get.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", get.Code, get.Body.String())
	}
	var got model.Grammar
	if err := json.Unmarshal(get.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, p := range got.Productions {
		if p.LHS == "U" && p.Status == model.ProductionUnreachable {
			return
		}
	}
	t.Fatalf("unreachable production status not persisted: %+v", got.Productions)
}

func serveBug07JSON(h http.Handler, rec *httptest.ResponseRecorder, method, path, body string) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
}
