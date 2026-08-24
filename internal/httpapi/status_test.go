package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

// TestStatusOfMapsWrappedNotFoundTo404 guards the regression where a
// not_found error produced by the store and wrapped via fmt.Errorf("...: %w", err)
// was mapped to 500 because CodeOf only did a direct type assertion.
func TestStatusOfMapsWrappedNotFoundTo404(t *testing.T) {
	wrapped := fmt.Errorf("lookup grammar: %w", model.NewNotFound("grammar 99999"))
	if got := statusOf(wrapped); got != http.StatusNotFound {
		t.Fatalf("statusOf(wrapped not_found) = %d, want %d", got, http.StatusNotFound)
	}
	// direct not_found (handlers also construct these inline) must stay 404
	if got := statusOf(model.NewNotFound("contract")); got != http.StatusNotFound {
		t.Fatalf("statusOf(direct not_found) = %d, want %d", got, http.StatusNotFound)
	}
}

// TestGetMissingGrammarReturns404 drives the full handler chain for a
// grammar id that does not exist and asserts a 404 response.
func TestGetMissingGrammarReturns404(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "miss.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	handler := New(service.New(db)).Handler()
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/grammars/99999", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("GET missing grammar status = %d, want %d, body = %s", rr.Code, http.StatusNotFound, rr.Body.String())
	}
}
