package monitoring

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
)

func TestHealth(t *testing.T) {
	e := echo.New()
	HealthRouter(e)

	database.DB = nil

	// Test livez
	req := httptest.NewRequest("GET", "/livez", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("livez expected 200, got %d", rec.Code)
	}

	// Test readyz without DB
	req = httptest.NewRequest("GET", "/readyz", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 503 {
		t.Errorf("readyz expected 503, got %d", rec.Code)
	}
	var res map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res["status"] != "unavailable" {
		t.Errorf("readyz expected unavailable, got %s", res["status"])
	}

	// Test readyz with DB
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	req = httptest.NewRequest("GET", "/readyz", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("readyz expected 200, got %d", rec.Code)
	}
}
