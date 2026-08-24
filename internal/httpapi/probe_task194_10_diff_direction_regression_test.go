package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/contract"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestBug10_DiffKeepsBaseTargetDirection(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "diff.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(service.New(db)).Handler()
	baseID := createBug10Grammar(t, h, "base", []string{"a"})
	targetID := createBug10Grammar(t, h, "target", []string{"a", "b"})

	record := httptest.NewRecorder()
	h.ServeHTTP(record, httptest.NewRequest(http.MethodGet, "/api/grammars/"+targetID+"/diff?base="+baseID, nil))
	if record.Code != http.StatusOK {
		t.Fatalf("diff status=%d body=%s", record.Code, record.Body.String())
	}
	var diff contract.Diff
	if err := json.Unmarshal(record.Body.Bytes(), &diff); err != nil {
		t.Fatal(err)
	}
	if diff.BaseName != "base" || diff.TargetName != "target" {
		t.Fatalf("diff direction reversed: %+v", diff)
	}
	if !containsBug10(diff.AddedTerminals, "b") {
		t.Fatalf("new terminal missing from target diff: %+v", diff)
	}
	if !containsBug10(diff.AddedProductions, `S->"b"`) {
		t.Fatalf("new production missing from target diff: %+v", diff)
	}
}

func createBug10Grammar(t *testing.T, h http.Handler, name string, terminals []string) string {
	create := httptest.NewRecorder()
	serveBug10JSON(h, create, http.MethodPost, "/api/grammars", fmt.Sprintf(`{"name":%q,"start_symbol":"S"}`, name))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var g model.Grammar
	if err := json.Unmarshal(create.Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("%d", g.ID)
	for _, terminal := range terminals {
		record := httptest.NewRecorder()
		serveBug10JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/terminals", fmt.Sprintf(`{"name":%q}`, terminal))
		if record.Code != http.StatusOK {
			t.Fatalf("terminal status=%d body=%s", record.Code, record.Body.String())
		}
	}
	for _, terminal := range terminals {
		record := httptest.NewRecorder()
		body := fmt.Sprintf(`{"lhs":"S","rhs":["T:%s"]}`, terminal)
		serveBug10JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/productions", body)
		if record.Code != http.StatusCreated {
			t.Fatalf("production status=%d body=%s", record.Code, record.Body.String())
		}
	}
	return id
}

func containsBug10(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func serveBug10JSON(h http.Handler, rec *httptest.ResponseRecorder, method, path, body string) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
}
