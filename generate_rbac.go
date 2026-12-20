package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"main.go": `package rbac

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
	"gorm.io/gorm"
)

const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleAuthor = "author"

	DefaultRole = RoleAuthor
	SuperRole   = RoleAdmin

	PermissionUsersManage   = "users.manage"
	PermissionRecipesCreate = "recipes.create"
	PermissionRecipesUpdate = "recipes.update"
	PermissionRecipesDelete = "recipes.delete"
	PermissionRecipesPublish= "recipes.publish"
	PermissionCoursesCreate = "courses.create"
	PermissionCoursesUpdate = "courses.update"
	PermissionCoursesDelete = "courses.delete"
	PermissionCoursesPublish= "courses.publish"
	PermissionPostsCreate   = "posts.create"
	PermissionPostsUpdate   = "posts.update"
	PermissionPostsDelete   = "posts.delete"
	PermissionPostsPublish  = "posts.publish"
)

var specRoles = []struct {
	Name        string
	Permissions []string
}{
	{
		Name: RoleAdmin,
		Permissions: []string{
			PermissionUsersManage,
			PermissionRecipesCreate, PermissionRecipesUpdate, PermissionRecipesDelete, PermissionRecipesPublish,
			PermissionCoursesCreate, PermissionCoursesUpdate, PermissionCoursesDelete, PermissionCoursesPublish,
			PermissionPostsCreate, PermissionPostsUpdate, PermissionPostsDelete, PermissionPostsPublish,
		},
	},
	{
		Name: RoleEditor,
		Permissions: []string{
			PermissionRecipesCreate, PermissionRecipesUpdate, PermissionRecipesDelete, PermissionRecipesPublish,
			PermissionCoursesCreate, PermissionCoursesUpdate, PermissionCoursesDelete, PermissionCoursesPublish,
			PermissionPostsCreate, PermissionPostsUpdate, PermissionPostsDelete, PermissionPostsPublish,
		},
	},
	{
		Name: RoleAuthor,
		Permissions: []string{
			PermissionPostsCreate, PermissionPostsUpdate,
		},
	},
}

func GetRoles() []string {
	var roles []string
	for _, r := range specRoles {
		roles = append(roles, r.Name)
	}
	return roles
}

func GetPermissions(role string) []string {
	for _, r := range specRoles {
		if r.Name == role {
			return r.Permissions
		}
	}
	return nil
}

func EnsureDefaultRoles() error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		for _, specRole := range specRoles {
			var perms []types.Permission
			for _, pName := range specRole.Permissions {
				var p types.Permission
				if err := tx.Where("name = ?", pName).FirstOrCreate(&p, types.Permission{Name: pName}).Error; err != nil {
					return fmt.Errorf("ensure permission %s: %w", pName, err)
				}
				perms = append(perms, p)
			}

			var role types.Role
			if err := tx.Where("name = ?", specRole.Name).FirstOrCreate(&role, types.Role{Name: specRole.Name}).Error; err != nil {
				return fmt.Errorf("ensure role %s: %w", specRole.Name, err)
			}

			if err := tx.Model(&role).Association("Permissions").Replace(perms); err != nil {
				return fmt.Errorf("replace permissions for role %s: %w", specRole.Name, err)
			}
		}
		return nil
	})
}

func UserMissingPermissions(user *types.User, permissions ...string) []string {
	if user == nil {
		return permissions
	}
	if user.HasRole(SuperRole) {
		return nil
	}
	var missing []string
	for _, p := range permissions {
		if !user.HasPermission(p) {
			missing = append(missing, p)
		}
	}
	return missing
}

func HasPermission(c *echo.Context, permissions ...string) bool {
	s, ok := c.Get("session").(*types.Session)
	if !ok || s.User == nil {
		return false
	}
	missing := UserMissingPermissions(s.User, permissions...)
	return len(missing) == 0
}

func HasAnyRole(c *echo.Context, roles ...string) bool {
	s, ok := c.Get("session").(*types.Session)
	if !ok || s.User == nil {
		return false
	}
	if s.User.HasRole(SuperRole) {
		return true
	}
	for _, r := range roles {
		if s.User.HasRole(r) {
			return true
		}
	}
	return false
}

func RequirePermission(permissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			s, ok := c.Get("session").(*types.Session)
			var missing []string
			if !ok || s == nil || s.User == nil {
				missing = permissions
			} else {
				missing = UserMissingPermissions(s.User, permissions...)
			}
			
			if len(missing) > 0 {
				multilog.Debug("rbac", "permission denied", map[string]interface{}{
					"missing": missing,
				})
				return c.JSON(403, fmt.Sprintf("%s permissions required", strings.Join(missing, ", ")))
			}
			return next(c)
		}
	}
}
`,
		"rbac_test.go": `package rbac

import (
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-types"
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
`,
	}

	for name, content := range files {
		os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/rbac", 0755)
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/rbac/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote rbac files")
}
