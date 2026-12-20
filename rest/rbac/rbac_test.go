package rbac

import (
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
)

func TestEnsureDefaultRoles(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	// Clear out
	database.DB.Exec("DELETE FROM roles")
	database.DB.Exec("DELETE FROM permissions")

	err = EnsureDefaultRoles()
	if err != nil {
		t.Fatalf("EnsureDefaultRoles failed: %v", err)
	}

	var roles []types.Role
	database.DB.Preload("Permissions").Find(&roles)
	if len(roles) != 3 {
		t.Errorf("expected 3 roles, got %d", len(roles))
	}

	// Should be idempotent
	err = EnsureDefaultRoles()
	if err != nil {
		t.Fatalf("EnsureDefaultRoles second call failed: %v", err)
	}
}

func TestUserMissingPermissions(t *testing.T) {
	u := &types.User{
		Roles: []types.UserRole{
			{Role: &types.Role{Name: "author", Permissions: []types.Permission{{Name: "posts.create"}}}},
		},
	}
	missing := UserMissingPermissions(u, "posts.create", "users.manage")
	if len(missing) != 1 || missing[0] != "users.manage" {
		t.Errorf("expected [users.manage], got %v", missing)
	}

	uAdmin := &types.User{
		Roles: []types.UserRole{{Role: &types.Role{Name: "admin"}}},
	}
	missing = UserMissingPermissions(uAdmin, "users.manage")
	if len(missing) != 0 {
		t.Errorf("expected admin to bypass")
	}

	if len(UserMissingPermissions(nil, "p1")) != 1 {
		t.Errorf("expected missing for nil user")
	}
}

func TestRequirePermission(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mw := RequirePermission("users.manage")
	err := mw(func(c *echo.Context) error { return nil })(c)
	if err != nil {
		t.Errorf("expected no middleware err, got %v", err)
	}
	if rec.Code != 403 {
		t.Errorf("expected 403, got %d", rec.Code)
	}
	if rec.Body.String() != "\"users.manage permissions required\"\n" {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}

func TestHasPermission(t *testing.T) {
	e := echo.New()
	c := e.NewContext(nil, nil)

	if HasPermission(c, "p1") {
		t.Error("expected false for no session")
	}

	c.Set("session", &types.Session{
		User: &types.User{
			Roles: []types.UserRole{
				{Role: &types.Role{Name: "admin"}},
			},
		},
	})
	if !HasPermission(c, "p1") {
		t.Error("expected true for admin")
	}
}

func TestHasAnyRole(t *testing.T) {
	e := echo.New()
	c := e.NewContext(nil, nil)

	if HasAnyRole(c, "editor") {
		t.Error("expected false for no session")
	}

	c.Set("session", &types.Session{
		User: &types.User{
			Roles: []types.UserRole{
				{Role: &types.Role{Name: "author"}},
			},
		},
	})
	if HasAnyRole(c, "editor") {
		t.Error("expected false for author")
	}
	if !HasAnyRole(c, "author") {
		t.Error("expected true for author")
	}
}
