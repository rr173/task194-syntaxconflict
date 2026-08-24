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

func TestBug08_ConflictResolutionStatusSurvivesRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "conflict-status.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	h := New(service.New(db)).Handler()
	id := createBug08Grammar(t, h)

	construct := httptest.NewRecorder()
	serveBug08JSON(h, construct, http.MethodPost, "/api/grammars/"+id+"/construct", "{}")
	if construct.Code != http.StatusOK {
		t.Fatalf("construct status=%d body=%s", construct.Code, construct.Body.String())
	}
	conflicts := httptest.NewRecorder()
	h.ServeHTTP(conflicts, httptest.NewRequest(http.MethodGet, "/api/grammars/"+id+"/conflicts", nil))
	if conflicts.Code != http.StatusOK {
		t.Fatalf("conflicts status=%d body=%s", conflicts.Code, conflicts.Body.String())
	}
	var list []model.Conflict
	if err := json.Unmarshal(conflicts.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("expected at least one conflict")
	}
	conflictID := fmt.Sprintf("%d", list[0].ID)
	resolve := httptest.NewRecorder()
	serveBug08JSON(h, resolve, http.MethodPost, "/api/conflicts/"+conflictID+"/resolve", `{"kind":"accept_ambiguous","detail":"reviewed"}`)
	if resolve.Code != http.StatusCreated {
		t.Fatalf("resolve status=%d body=%s", resolve.Code, resolve.Body.String())
	}
	assertBug08Status(t, h, conflictID, model.ConflictKeptAmbiguous, "live")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertBug08Status(t, New(service.New(reopened)).Handler(), conflictID, model.ConflictKeptAmbiguous, "restarted")
}

func createBug08Grammar(t *testing.T, h http.Handler) string {
	create := httptest.NewRecorder()
	serveBug08JSON(h, create, http.MethodPost, "/api/grammars", `{"name":"ambiguous","start_symbol":"E"}`)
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
		serveBug08JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/terminals", fmt.Sprintf(`{"name":%q}`, terminal))
		if record.Code != http.StatusOK {
			t.Fatalf("terminal status=%d body=%s", record.Code, record.Body.String())
		}
	}
	for _, production := range []string{
		`{"lhs":"E","rhs":["E","T:+","E"]}`,
		`{"lhs":"E","rhs":["T:num"]}`,
	} {
		record := httptest.NewRecorder()
		serveBug08JSON(h, record, http.MethodPost, "/api/grammars/"+id+"/productions", production)
		if record.Code != http.StatusCreated {
			t.Fatalf("production status=%d body=%s", record.Code, record.Body.String())
		}
	}
	return id
}

func assertBug08Status(t *testing.T, h http.Handler, id string, want model.ConflictStatus, phase string) {
	record := httptest.NewRecorder()
	h.ServeHTTP(record, httptest.NewRequest(http.MethodGet, "/api/conflicts/"+id, nil))
	if record.Code != http.StatusOK {
		t.Fatalf("%s conflict status=%d body=%s", phase, record.Code, record.Body.String())
	}
	var c model.Conflict
	if err := json.Unmarshal(record.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if c.Status != want {
		t.Fatalf("%s conflict lifecycle status=%q want %q", phase, c.Status, want)
	}
}

func serveBug08JSON(h http.Handler, rec *httptest.ResponseRecorder, method, path, body string) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
}
