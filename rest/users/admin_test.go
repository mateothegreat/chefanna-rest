package users

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	corepaseto "aidanwoods.dev/go-paseto"
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/rbac"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
)

func TestAdmin(t *testing.T) {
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

	rbac.EnsureDefaultRoles()

	user := types.User{Email: "adminsearch@example.com"}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	var adminRole types.Role
	database.DB.Where("name = ?", "admin").First(&adminRole)
	database.DB.Create(&types.UserRole{UserID: user.ID, RoleID: adminRole.ID})

	e := echo.New()
	Router(e)

	session := types.Session{UserID: user.ID}
	database.DB.Create(&session)
	exp := time.Now().Add(time.Hour)
	token := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: session.ID}, exp)
	authHeader := "Bearer " + token

	// GET /users
	req := httptest.NewRequest("GET", "/users?terms=adminsearch", nil)
	req.Header.Set("Authorization", authHeader)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// GET /users/:id
	req = httptest.NewRequest("GET", "/users/"+user.ID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// PUT /users/:id/roles
	body, _ := json.Marshal(UpdateRolesRequest{Roles: []string{"editor", "admin"}})
	req = httptest.NewRequest("PUT", "/users/"+user.ID+"/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// Unknown role
	body, _ = json.Marshal(UpdateRolesRequest{Roles: []string{"unknown_role"}})
	req = httptest.NewRequest("PUT", "/users/"+user.ID+"/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("expected 400 for unknown role, got %d", rec.Code)
	}
}
