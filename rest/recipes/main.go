package recipes

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/middleware"
	"github.com/mateothegreat/chefanna-rest/rbac"
)

func Router(e *echo.Echo) {
	public := e.Group("")
	protected := e.Group("", middleware.SessionMiddleware())

	public.GET("/recipes/:id", GetHandler)
	public.GET("/recipes", SearchHandler)
	protected.POST("/recipes", CreateHandler, rbac.RequirePermission(rbac.PermissionRecipesCreate))
	protected.PATCH("/recipes/:id", UpdateHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.DELETE("/recipes/:id", DeleteHandler, rbac.RequirePermission(rbac.PermissionRecipesDelete))
	protected.POST("/recipes/:id/ingredients", CreateIngredientHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.PATCH("/ingredients/:id", UpdateIngredientHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.DELETE("/ingredients/:id", DeleteIngredientHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.POST("/recipes/:id/steps", CreateStepHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.PATCH("/steps/:id", UpdateStepHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.DELETE("/steps/:id", DeleteStepHandler, rbac.RequirePermission(rbac.PermissionRecipesUpdate))
	protected.POST("/recipes/:id/status", ChangeStatusRecipeHandler, rbac.RequirePermission(rbac.PermissionRecipesPublish))
}
