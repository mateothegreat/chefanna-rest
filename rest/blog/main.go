package blog

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/middleware"
	"github.com/mateothegreat/chefanna-rest/rbac"
)

func Router(e *echo.Echo) {
	public := e.Group("")
	protected := e.Group("", middleware.SessionMiddleware())

	public.GET("/posts/:id", GetHandler)
	public.GET("/posts", SearchHandler)
	protected.POST("/posts", CreateHandler, rbac.RequirePermission(rbac.PermissionPostsCreate))
	protected.PATCH("/posts/:id", UpdateHandler, rbac.RequirePermission(rbac.PermissionPostsUpdate))
	protected.DELETE("/posts/:id", DeleteHandler, rbac.RequirePermission(rbac.PermissionPostsDelete))
	protected.POST("/posts/:id/status", ChangeStatusPostHandler, rbac.RequirePermission(rbac.PermissionPostsPublish))
}
