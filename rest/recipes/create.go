package recipes

import (
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
)

type CreateRequest struct {
	Slug        string                 `json:"slug" validate:"required,max=255"`
	Title       string                 `json:"title" validate:"required,max=255"`
	Summary     string                 `json:"summary" validate:"max=2000"`
	Category    types.RecipeCategory   `json:"category" validate:"required"`
	Difficulty  types.RecipeDifficulty `json:"difficulty" validate:"required"`
	Tags        string                 `json:"tags" validate:"max=255"`
	PrepMinutes int64                  `json:"prep_minutes" validate:"min=0"`
	CookMinutes int64                  `json:"cook_minutes" validate:"min=0"`
	Servings    int64                  `json:"servings" validate:"required,min=1"`
	Image       string                 `json:"image" validate:"max=500"`
}

func CreateHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req CreateRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	if !req.Category.Valid() {
		return c.JSON(400, "invalid category value")
	}
	if !req.Difficulty.Valid() {
		return c.JSON(400, "invalid difficulty value")
	}

	record, err := Create(req)
	if err != nil {
		return util.HandleException(c, 500, "could not create recipe", err)
	}
	multilog.Debug("recipes", "created recipe", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func Create(req CreateRequest) (*types.Recipe, error) {
	record := types.Recipe{
		Slug:        req.Slug,
		Title:       req.Title,
		Summary:     req.Summary,
		Category:    req.Category,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		PrepMinutes: req.PrepMinutes,
		CookMinutes: req.CookMinutes,
		Servings:    req.Servings,
		Image:       req.Image,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create recipe: %w", err)
	}
	return &record, nil
}
