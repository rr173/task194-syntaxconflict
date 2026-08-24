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

func TestBug09_CounterexampleSurvivesSearchAndRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "counterexample.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	h := New(service.New(db)).Handler()
	id := createBug09Grammar(t, h)
	construct := httptest.NewRecorder()
	serveBug09JSON(h, construct, http.MethodPost, "/api/grammars/"+id+"/construct", "{}")
	if construct.Code != http.StatusOK {
		t.Fatalf("construct status=%d body=%s", construct.Code, construct.Body.String())
	}
	conflicts := httptest.NewRecorder()
	h.ServeHTTP(conflicts, httptest.NewRequest(http.MethodGet, "/api/grammars/"+id+"/conflicts", nil))
	var list []model.Conflict
	if conflicts.Code != http.StatusOK || json.Unmarshal(conflicts.Body.Bytes(), &list) != nil || len(list) == 0 {
		t.Fatalf("expected conflict list, status=%d body=%s", conflicts.Code, conflicts.Body.String())
	}
	conflictID := fmt.Sprintf("%d", list[0].ID)
	search := httptest.NewRecorder()
	h.ServeHTTP(search, httptest.NewRequest(http.MethodPost, "/api/conflicts/"+conflictID+"/search", nil))
	if search.Code != http.StatusOK {
		t.Fatalf("search status=%d body=%s", search.Code, search.Body.String())
	}
	var ce model.Counterexample
	if err := json.Unmarshal(search.Body.Bytes(), &ce); err != nil {
		t.Fatal(err)
	}
	if ce.ID == 0 || len(ce.Tokens) == 0 || !ce.IsVerified {
		t.Fatalf("invalid search result: %+v", ce)
	}
	assertBug09Counterexample(t, h, conflictID, ce.ID, "live")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertBug09Counterexample(t, New(service.New(reopened)).Handler(), conflictID, ce.ID, "restarted")
}

func createBug09Grammar(t *testing.T, h http.Handler) string {
	create := httptest.NewRecorder()
	serveBug09JSON(h, create, http.MethodPost, "/api/grammars", `{"name":"counterexample","start_symbol":"E"}`)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var g model.Grammar
	if err := json.Unmarshal(create.Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("%d", g.ID)
	for _, terminal := range []string{"num", "+"} {
		record := httptest.NewRecorder()
		serveBug09JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/terminals", fmt.Sprintf(`{"name":%q}`, terminal))
		if record.Code != http.StatusOK {
			t.Fatalf("terminal status=%d body=%s", record.Code, record.Body.String())
		}
	}
	for _, production := range []string{
		`{"lhs":"E","rhs":["E","T:+","E"]}`,
		`{"lhs":"E","rhs":["T:num"]}`,
	} {
		record := httptest.NewRecorder()
		serveBug09JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/productions", production)
		if record.Code != http.StatusCreated {
			t.Fatalf("production status=%d body=%s", record.Code, record.Body.String())
		}
	}
	return id
}

func assertBug09Counterexample(t *testing.T, h http.Handler, conflictID string, wantID int64, phase string) {
	record := httptest.NewRecorder()
	h.ServeHTTP(record, httptest.NewRequest(http.MethodGet, "/api/conflicts/"+conflictID+"/counterexample", nil))
	if record.Code != http.StatusOK {
		t.Fatalf("%s counterexample status=%d body=%s", phase, record.Code, record.Body.String())
	}
	var ce model.Counterexample
	if err := json.Unmarshal(record.Body.Bytes(), &ce); err != nil {
		t.Fatal(err)
	}
	if ce.ID != wantID || len(ce.Tokens) == 0 || !ce.IsVerified {
		t.Fatalf("%s counterexample mismatch: %+v", phase, ce)
	}
}

func serveBug09JSON(h http.Handler, rec *httptest.ResponseRecorder, method, path, body string) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
}
