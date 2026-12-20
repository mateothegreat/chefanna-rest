package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"sessions.go": `package sessions

import (
	"fmt"
	"time"

	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
)

func Issue(userID string) (string, error) {
	session := types.Session{
		UserID: userID,
	}

	if err := database.DB.Create(&session).Error; err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	exp := time.Now().Add(time.Duration(conf.Config.Session.Duration) * time.Hour)
	token, err := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: session.ID}, exp)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return token, nil
}
`,
		"sessions_test.go": `package sessions

import (
	"os"
	"testing"
	"time"

	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
)

func TestIssue(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	// Need a dummy conf and keys
	conf.Config = &conf.Conf{}
	conf.Config.Session.Duration = 1
	secret := paseto.NewV4AsymmetricSecretKey()
	conf.PasetoKeys = &paseto.PasetoKeys{
		PrivateKey: secret,
		PublicKey:  secret.Public(),
	}

	// Create user
	user := types.User{Email: "testissue@example.com"}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	token, err := Issue(user.ID)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if token == "" {
		t.Error("expected token")
	}

	var parsed types.Session
	parsed, err = paseto.PasetoParse[types.Session](conf.PasetoKeys.PrivateKey, token)
	if err != nil {
		t.Fatalf("PasetoParse failed: %v", err)
	}

	var session types.Session
	err = database.DB.First(&session, "id = ?", parsed.ID).Error
	if err != nil {
		t.Fatalf("session not found: %v", err)
	}
	if session.UserID != user.ID {
		t.Errorf("expected user ID %s, got %s", user.ID, session.UserID)
	}
}
`,
		"session.go": `package middleware

import (
	"strings"

	"github.com/labstack/echo/v5"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
)

func SessionMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token := ""
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			} else {
				token = c.QueryParam("token")
			}

			invalid := func() error {
				return echo.NewHTTPError(401, "invalid or expired session")
			}

			if token == "" {
				return invalid()
			}

			// PasetoParse signature requires checking
			parsed, err := paseto.PasetoParse[types.Session](conf.PasetoKeys.PrivateKey, token)
			if err != nil {
				multilog.Debug("middleware", "invalid token", map[string]interface{}{"error": err.Error()})
				return invalid()
			}

			var session types.Session
			err = database.DB.Preload("User").Preload("User.Roles.Role.Permissions").First(&session, "id = ?", parsed.ID).Error
			if err != nil {
				multilog.Debug("middleware", "session not found", map[string]interface{}{"error": err.Error(), "session_id": parsed.ID})
				return invalid()
			}

			c.Set("session", &session)
			return next(c)
		}
	}
}
`,
		"session_test.go": `package middleware

import (
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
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

	secret := paseto.NewV4AsymmetricSecretKey()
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
	token, _ := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: session.ID}, exp)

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
	token2, _ := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: "nonexistent"}, exp)
	c = testRequest(token2, true)
	err = mw(func(c *echo.Context) error { return nil })(c)
	if he, ok := err.(*echo.HTTPError); !ok || he.Code != 401 {
		t.Errorf("expected 401 HTTPError")
	}
}
`,
	}

	for name, content := range files {
		var path string
		if name == "sessions.go" || name == "sessions_test.go" {
			path = "sessions"
		} else {
			path = "middleware"
		}
		os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/"+path, 0755)
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+path+"/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote session files")
}
