package users

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	types "github.com/mateothegreat/chefanna-types"
)

func TestMe(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/users/me", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	c.Set("session", &types.Session{
		User: &types.User{ID: "u1", Email: "me@example.com"},
	})

	err := MeHandler(c)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var u types.User
	json.Unmarshal(rec.Body.Bytes(), &u)
	if u.ID != "u1" {
		t.Errorf("expected u1, got %s", u.ID)
	}
}
