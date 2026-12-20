package util

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestHandleException(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := HandleException(c, 400, "bad request", errors.New("underlying"))
	if err != nil {
		t.Errorf("expected no error from handler, got %v", err)
	}
	if rec.Code != 400 {
		t.Errorf("expected 400, got %d", rec.Code)
	}
	if rec.Body.String() != `{"message":"bad request"}`+"\n" {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}
