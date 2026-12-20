package middleware

import (
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/multilog"
)

func SessionMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token := ""
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			} else {
				token = c.QueryParam("token")
			}

			invalid := func() error {
				return echo.NewHTTPError(401, "invalid or expired session")
			}

			if token == "" {
				return invalid()
			}

			// PasetoParse signature requires checking
			parsed, err := paseto.PasetoParse[types.Session](conf.PasetoKeys.PrivateKey, token)
			if err != nil {
				multilog.Debug("middleware", "invalid token", map[string]interface{}{"error": err.Error()})
				return invalid()
			}

			var session types.Session
			err = database.DB.Preload("User").Preload("User.Roles.Role.Permissions").First(&session, "id = ?", parsed.ID).Error
			if err != nil {
				multilog.Debug("middleware", "session not found", map[string]interface{}{"error": err.Error(), "session_id": parsed.ID})
				return invalid()
			}

			c.Set("session", &session)
			return next(c)
		}
	}
}
