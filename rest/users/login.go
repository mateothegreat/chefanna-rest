package users

import (
	"errors"
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/sessions"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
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
