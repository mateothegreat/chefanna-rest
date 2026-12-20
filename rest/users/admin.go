package users

import (
	"errors"
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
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
	Roles []string `json:"roles" validate:"required"`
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
