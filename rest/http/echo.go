package http

import (
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/mateothegreat/chefanna-rest/conf"
	_ "github.com/mateothegreat/chefanna-rest/docs"
	"github.com/mateothegreat/chefanna-rest/monitoring"
	"github.com/mateothegreat/chefanna-rest/users"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func NewEcho() *echo.Echo {
	e := echo.NewWithConfig(echo.Config{NoGroupAutoRegister404Routes: true})
	e.Use(monitoring.OtelMiddleware)

	var origins []string
	for _, o := range strings.Split(conf.Config.CORS.AllowedOrigins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "X-Requested-With", "Content-Type", "Accept", "Authorization"},
	}))

	monitoring.HealthRouter(e)

	// ROUTER REGISTRATION BLOCK
	users.Router(e)

	e.GET("/swagger/*", echo.WrapHandler(httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json"))))
	// End ROUTER REGISTRATION BLOCK

	return e
}
