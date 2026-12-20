package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"admin.go": `package users

import (
	"errors"
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	"github.com/mateothegreat/chefanna-types"
	"gorm.io/gorm"
)

func SearchUsersHandler(c *echo.Context) error {
	terms := strings.TrimSpace(c.QueryParam("terms"))
	
	size := 100
	if c.QueryParam("size") != "" {
		fmt.Sscanf(c.QueryParam("size"), "%d", &size)
		if size < 1 {
			size = 100
		} else if size > 500 {
			size = 500
		}
	}

	var users []types.User
	query := database.DB.Preload("Roles.Role.Permissions").Order("email asc").Limit(size)

	if terms != "" {
		like := "%" + strings.ToLower(terms) + "%"
		query = query.Where("LOWER(email) LIKE ? OR LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(full_name) LIKE ?", like, like, like, like)
	}

	if err := query.Find(&users).Error; err != nil {
		return util.HandleException(c, 500, "could not search users", err)
	}

	if len(users) == 0 {
		return c.JSON(200, []types.User{})
	}
	return c.JSON(200, users)
}

func GetUserHandler(c *echo.Context) error {
	var user types.User
	if err := database.DB.Preload("Roles.Role.Permissions").Where("id = ?", c.Param("id")).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(404, "user not found")
		}
		return util.HandleException(c, 500, "could not get user", err)
	}
	return c.JSON(200, user)
}

type UpdateRolesRequest struct {
	Roles []string ` + "`" + `json:"roles" validate:"required"` + "`" + `
}

func UpdateRolesHandler(c *echo.Context) error {
	var req UpdateRolesRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	id := c.Param("id")

	user, err := UpdateRoles(id, req.Roles)
	if err != nil {
		if errors.Is(err, ErrUnknownRole) {
			return util.HandleException(c, 400, err.Error(), nil)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(404, "user not found")
		}
		return util.HandleException(c, 500, "could not update roles", err)
	}
	return c.JSON(200, user)
}

var ErrUnknownRole = errors.New("unknown role")

func UpdateRoles(userID string, roleNames []string) (*types.User, error) {
	var user types.User
	if err := database.DB.Preload("Roles.Role.Permissions").Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var newRoles []types.UserRole
		for _, name := range roleNames {
			var role types.Role
			if err := tx.Where("name = ?", name).First(&role).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("%w: %s", ErrUnknownRole, name)
				}
				return err
			}
			newRoles = append(newRoles, types.UserRole{UserID: user.ID, RoleID: role.ID})
		}
		
		if err := tx.Where("user_id = ?", user.ID).Delete(&types.UserRole{}).Error; err != nil {
			return err
		}
		if len(newRoles) > 0 {
			if err := tx.Create(&newRoles).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	database.DB.Preload("Roles.Role.Permissions").Where("id = ?", userID).First(&user)
	return &user, nil
}
`,
		"admin_test.go": `package users

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/rbac"
	"github.com/mateothegreat/chefanna-types"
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

	rbac.EnsureDefaultRoles()

	user := types.User{Email: "adminsearch@example.com"}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	e := echo.New()
	Router(e)

	// GET /users
	req := httptest.NewRequest("GET", "/users?terms=adminsearch", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("session", &types.Session{User: &types.User{Roles: []types.UserRole{{Role: &types.Role{Name: "admin"}}}}})
	SearchUsersHandler(c)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// GET /users/:id
	req = httptest.NewRequest("GET", "/", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(user.ID)
	c.Set("session", &types.Session{User: &types.User{Roles: []types.UserRole{{Role: &types.Role{Name: "admin"}}}}})
	GetUserHandler(c)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// PUT /users/:id/roles
	body, _ := json.Marshal(UpdateRolesRequest{Roles: []string{"editor"}})
	req = httptest.NewRequest("PUT", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(user.ID)
	c.Set("session", &types.Session{User: &types.User{Roles: []types.UserRole{{Role: &types.Role{Name: "admin"}}}}})
	UpdateRolesHandler(c)
	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	// Unknown role
	body, _ = json.Marshal(UpdateRolesRequest{Roles: []string{"unknown_role"}})
	req = httptest.NewRequest("PUT", "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(user.ID)
	UpdateRolesHandler(c)
	if rec.Code != 400 {
		t.Errorf("expected 400 for unknown role, got %d", rec.Code)
	}
}
`,
	}

	for name, content := range files {
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/users/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote users-admin files")
}
