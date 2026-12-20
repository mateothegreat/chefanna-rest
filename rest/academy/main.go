package academy

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/middleware"
	"github.com/mateothegreat/chefanna-rest/rbac"
)

func Router(e *echo.Echo) {
	public := e.Group("")
	protected := e.Group("", middleware.SessionMiddleware())

	public.GET("/courses/:id", GetHandler)
	public.GET("/courses", SearchHandler)
	protected.POST("/courses", CreateHandler, rbac.RequirePermission(rbac.PermissionCoursesCreate))
	protected.PATCH("/courses/:id", UpdateHandler, rbac.RequirePermission(rbac.PermissionCoursesUpdate))
	protected.DELETE("/courses/:id", DeleteHandler, rbac.RequirePermission(rbac.PermissionCoursesDelete))
	protected.POST("/courses/:id/lessons", CreateLessonHandler, rbac.RequirePermission(rbac.PermissionCoursesUpdate))
	protected.PATCH("/lessons/:id", UpdateLessonHandler, rbac.RequirePermission(rbac.PermissionCoursesUpdate))
	protected.DELETE("/lessons/:id", DeleteLessonHandler, rbac.RequirePermission(rbac.PermissionCoursesUpdate))
	protected.POST("/courses/:id/status", ChangeStatusCourseHandler, rbac.RequirePermission(rbac.PermissionCoursesPublish))
}
