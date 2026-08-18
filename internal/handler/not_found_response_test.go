package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMissingResourcesReturnNotFound(t *testing.T) {
	srv := newTestServer()
	paths := []string{
		"/api/employees/missing-employee",
		"/api/expense-types/missing-type",
		"/api/expenses/missing-expense",
		"/api/receipts/missing-receipt",
		"/api/approvals/missing-approval",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			w := httptest.NewRecorder()
			srv.Routes().ServeHTTP(w, req)
			if w.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want %d", path, w.Code, http.StatusNotFound)
			}
		})
	}
}
