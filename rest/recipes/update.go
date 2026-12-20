package recipes

import (
	"errors"
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
	"gorm.io/gorm"
)

type UpdateRequest struct {
	Slug        *string                 `json:"slug" validate:"omitempty,max=255"`
	Title       *string                 `json:"title" validate:"omitempty,max=255"`
	Summary     *string                 `json:"summary" validate:"omitempty,max=2000"`
	Category    *types.RecipeCategory   `json:"category" validate:"omitempty"`
	Difficulty  *types.RecipeDifficulty `json:"difficulty" validate:"omitempty"`
	Tags        *string                 `json:"tags" validate:"omitempty,max=255"`
	PrepMinutes *int64                  `json:"prep_minutes" validate:"omitempty,min=0"`
	CookMinutes *int64                  `json:"cook_minutes" validate:"omitempty,min=0"`
	Servings    *int64                  `json:"servings" validate:"omitempty,min=1"`
	Image       *string                 `json:"image" validate:"omitempty,max=500"`
}

func UpdateHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	if req.Category != nil && !req.Category.Valid() {
		return c.JSON(400, "invalid category value")
	}
	if req.Difficulty != nil && !req.Difficulty.Valid() {
		return c.JSON(400, "invalid difficulty value")
	}

	record, err := Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrRecipeNotFound) {
			return c.JSON(404, "recipe not found")
		}
		return util.HandleException(c, 500, "could not update recipe", err)
	}
	multilog.Debug("recipes", "updated recipe", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func Update(id string, req UpdateRequest) (*types.Recipe, error) {
	var record types.Recipe
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecipeNotFound
		}
		return nil, err
	}
	updates := make(map[string]interface{})
	if req.Slug != nil {
		updates["slug"] = *req.Slug
	}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Summary != nil {
		updates["summary"] = *req.Summary
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Difficulty != nil {
		updates["difficulty"] = *req.Difficulty
	}
	if req.Tags != nil {
		updates["tags"] = *req.Tags
	}
	if req.PrepMinutes != nil {
		updates["prep_minutes"] = *req.PrepMinutes
	}
	if req.CookMinutes != nil {
		updates["cook_minutes"] = *req.CookMinutes
	}
	if req.Servings != nil {
		updates["servings"] = *req.Servings
	}
	if req.Image != nil {
		updates["image"] = *req.Image
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update recipe: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}
