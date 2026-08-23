package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func TestBug03_MissingGrammarKeepsNotFoundStatus(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "missing.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	rec := httptest.NewRecorder()
	New(service.New(db)).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/grammars/999", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing grammar status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
