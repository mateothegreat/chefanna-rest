package rbac

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
	"gorm.io/gorm"
)

const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleAuthor = "author"

	DefaultRole = RoleAuthor
	SuperRole   = RoleAdmin

	PermissionUsersManage    = "users.manage"
	PermissionRecipesCreate  = "recipes.create"
	PermissionRecipesUpdate  = "recipes.update"
	PermissionRecipesDelete  = "recipes.delete"
	PermissionRecipesPublish = "recipes.publish"
	PermissionCoursesCreate  = "courses.create"
	PermissionCoursesUpdate  = "courses.update"
	PermissionCoursesDelete  = "courses.delete"
	PermissionCoursesPublish = "courses.publish"
	PermissionPostsCreate    = "posts.create"
	PermissionPostsUpdate    = "posts.update"
	PermissionPostsDelete    = "posts.delete"
	PermissionPostsPublish   = "posts.publish"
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
