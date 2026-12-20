package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"main.go": `package users

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/middleware"
)

func Router(e *echo.Echo) {
	public := e.Group("")
	protected := e.Group("", middleware.SessionMiddleware())

	public.POST("/users/login", LoginHandler)
	protected.GET("/users/me", MeHandler)
}
`,
		"errors.go": `package users

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)
`,
		"login.go": `package users

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/sessions"
	"github.com/mateothegreat/chefanna-rest/util"
	"github.com/mateothegreat/chefanna-types"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Email    string ` + "`" + `json:"email" validate:"required,email"` + "`" + `
	Password string ` + "`" + `json:"password" validate:"required"` + "`" + `
}

type LoginResponse struct {
	Token string ` + "`" + `json:"token"` + "`" + `
}

func LoginHandler(c *echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	token, err := Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return c.JSON(401, "invalid email address or password")
		}
		return util.HandleException(c, 500, "could not log in", err)
	}

	return c.JSON(200, LoginResponse{Token: token})
}

func Login(email, password string) (string, error) {
	var user types.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("login find user: %w", err)
	}

	if user.Password == "" {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := sessions.Issue(user.ID)
	if err != nil {
		return "", fmt.Errorf("login issue session: %w", err)
	}

	return token, nil
}
`,
		"me.go": `package users

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-types"
)

func MeHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}
	return c.JSON(200, session.User)
}
`,
		"login_test.go": `package users

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
	"golang.org/x/crypto/bcrypt"
	corepaseto "aidanwoods.dev/go-paseto"
)

func TestLogin(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	if err := database.Open(uri); err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	conf.Config = &conf.Conf{}
	secret := corepaseto.NewV4AsymmetricSecretKey()
	conf.PasetoKeys = &paseto.PasetoKeys{
		PrivateKey: secret,
		PublicKey:  secret.Public(),
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	user := types.User{
		Email:    "login@example.com",
		Password: string(hash),
	}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	userSSO := types.User{Email: "sso@example.com", Password: ""}
	database.DB.Create(&userSSO)
	defer database.DB.Unscoped().Delete(&userSSO)

	e := echo.New()
	Router(e)

	tests := []struct {
		email string
		pass  string
		code  int
	}{
		{"login@example.com", "secret", 200},
		{"login@example.com", "wrong", 401},
		{"sso@example.com", "any", 401},
		{"none@example.com", "any", 401},
		{"bademail", "any", 400},
	}

	for _, tt := range tests {
		body, _ := json.Marshal(LoginRequest{Email: tt.email, Password: tt.pass})
		req := httptest.NewRequest("POST", "/users/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != tt.code {
			t.Errorf("login %s:%s expected %d, got %d", tt.email, tt.pass, tt.code, rec.Code)
		}
	}
}
`,
		"me_test.go": `package users

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-types"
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
`,
	}

	os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/users", 0755)
	for name, content := range files {
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/users/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote users-login files")
}
