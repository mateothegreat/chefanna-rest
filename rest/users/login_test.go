package users

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	corepaseto "aidanwoods.dev/go-paseto"
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"golang.org/x/crypto/bcrypt"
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
