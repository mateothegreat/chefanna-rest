package monitoring

import (
	"context"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/multilog"
)

const ProbeTimeout = 2 * time.Second

func HealthRouter(e *echo.Echo) {
	e.GET("/livez", livezHandler)
	e.GET("/readyz", readyzHandler)
	e.GET("/startupz", readyzHandler)
}

func livezHandler(c *echo.Context) error {
	return c.JSON(200, map[string]string{"status": "ok"})
}

func readyzHandler(c *echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), ProbeTimeout)
	defer cancel()

	err := database.Ping(ctx)
	if err != nil {
		multilog.Warn("monitoring", "health check failed", map[string]interface{}{"error": err.Error()})
		return c.JSON(503, map[string]interface{}{
			"status": "unavailable",
			"checks": map[string]string{"database": "unavailable"},
		})
	}

	return c.JSON(200, map[string]interface{}{
		"status": "ok",
		"checks": map[string]string{"database": "ok"},
	})
}
