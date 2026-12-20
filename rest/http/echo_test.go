package http

import (
	"net/http/httptest"
	"testing"

	"github.com/mateothegreat/chefanna-rest/conf"
)

func TestNewEcho(t *testing.T) {
	conf.Config = &conf.Conf{}
	conf.Config.CORS.AllowedOrigins = "http://localhost:5173,https://chefanna.co"

	e := NewEcho()

	req := httptest.NewRequest("GET", "/livez", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200 for /livez, got %d", rec.Code)
	}

	req = httptest.NewRequest("OPTIONS", "/livez", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("expected CORS header for allowed origin, got %s", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest("OPTIONS", "/livez", nil)
	req.Header.Set("Origin", "http://notallowed.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("expected no CORS header for disallowed origin")
	}

	req = httptest.NewRequest("GET", "/nope", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Errorf("expected 404 for unknown route, got %d", rec.Code)
	}
}
