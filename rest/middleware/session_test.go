package middleware

import (
	"net/http/httptest"
	"os"
	"testing"
	"time"

	corepaseto "aidanwoods.dev/go-paseto"
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
)

func TestSessionMiddleware(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	secret := corepaseto.NewV4AsymmetricSecretKey()
	conf.PasetoKeys = &paseto.PasetoKeys{
		PrivateKey: secret,
		PublicKey:  secret.Public(),
	}

	user := types.User{Email: "testmid@example.com"}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	session := types.Session{UserID: user.ID}
	database.DB.Create(&session)

	exp := time.Now().Add(time.Hour)
	token := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: session.ID}, exp)

	e := echo.New()
	mw := SessionMiddleware()

	testRequest := func(tokenStr string, header bool) *echo.Context {
		req := httptest.NewRequest("GET", "/test", nil)
		if tokenStr != "" {
			if header {
				req.Header.Set("Authorization", "Bearer "+tokenStr)
			} else {
				req = httptest.NewRequest("GET", "/test?token="+tokenStr, nil)
			}
		}
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		return c
	}

	// 1. Success header
	c := testRequest(token, true)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if err != nil {
		t.Errorf("expected success, got %v", err)
	}
	if s, ok := c.Get("session").(*types.Session); !ok || s.ID != session.ID {
		t.Errorf("expected session in context")
	}

	// 2. Success query
	c = testRequest(token, false)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if err != nil {
		t.Errorf("expected success from query")
	}

	// 3. No token
	c = testRequest("", false)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if he, ok := err.(*echo.HTTPError); !ok || he.Code != 401 {
		t.Errorf("expected 401 HTTPError")
	}

	// 4. Invalid token
	c = testRequest("badtoken", true)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if he, ok := err.(*echo.HTTPError); !ok || he.Code != 401 {
		t.Errorf("expected 401 HTTPError")
	}

	// 5. Unknown session
	token2 := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: "nonexistent"}, exp)
	c = testRequest(token2, true)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if he, ok := err.(*echo.HTTPError); !ok || he.Code != 401 {
		t.Errorf("expected 401 HTTPError")
	}
}
