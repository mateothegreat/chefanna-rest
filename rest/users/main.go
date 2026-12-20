package users

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/middleware"
	"github.com/mateothegreat/chefanna-rest/rbac"
)

func Router(e *echo.Echo) {
	public := e.Group("")
	protected := e.Group("", middleware.SessionMiddleware())

	public.POST("/users/login", LoginHandler)
	protected.GET("/users/me", MeHandler)

	protected.GET("/users", SearchUsersHandler, rbac.RequirePermission(rbac.PermissionUsersManage))
	protected.GET("/users/:id", GetUserHandler, rbac.RequirePermission(rbac.PermissionUsersManage))
	protected.PUT("/users/:id/roles", UpdateRolesHandler, rbac.RequirePermission(rbac.PermissionUsersManage))
}
