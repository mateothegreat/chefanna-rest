package users

import (
	"github.com/labstack/echo/v5"
	types "github.com/mateothegreat/chefanna-types"
)

func MeHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}
	return c.JSON(200, session.User)
}
