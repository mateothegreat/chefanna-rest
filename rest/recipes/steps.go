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

type CreateStepRequest struct {
	Position     int64  `json:"position" validate:"min=0"`
	Text         string `json:"text" validate:"required,max=4000"`
	TimerSeconds int64  `json:"timer_seconds" validate:"min=0"`
}

func CreateStepHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req CreateStepRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := CreateStep(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrRecipeNotFound) {
			return c.JSON(404, "recipe not found")
		}
		return util.HandleException(c, 500, "could not create step", err)
	}
	multilog.Debug("recipes", "created step", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func CreateStep(parentID string, req CreateStepRequest) (*types.Step, error) {
	var parent types.Recipe
	if err := database.DB.Select("id").First(&parent, "id = ?", parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecipeNotFound
		}
		return nil, err
	}
	record := types.Step{
		Position:     req.Position,
		Text:         req.Text,
		TimerSeconds: req.TimerSeconds,
		RecipeID:     parentID,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create step: %w", err)
	}
	return &record, nil
}

type UpdateStepRequest struct {
	Position     *int64  `json:"position" validate:"omitempty,min=0"`
	Text         *string `json:"text" validate:"omitempty,max=4000"`
	TimerSeconds *int64  `json:"timer_seconds" validate:"omitempty,min=0"`
}

func UpdateStepHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req UpdateStepRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := UpdateStep(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrStepNotFound) {
			return c.JSON(404, "step not found")
		}
		return util.HandleException(c, 500, "could not update step", err)
	}
	multilog.Debug("recipes", "updated step", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func UpdateStep(id string, req UpdateStepRequest) (*types.Step, error) {
	var record types.Step
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStepNotFound
		}
		return nil, err
	}
	updates := make(map[string]interface{})
	if req.Position != nil {
		updates["position"] = *req.Position
	}
	if req.Text != nil {
		updates["text"] = *req.Text
	}
	if req.TimerSeconds != nil {
		updates["timer_seconds"] = *req.TimerSeconds
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update step: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}

func DeleteStepHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	err := DeleteStep(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrStepNotFound) {
			return c.JSON(404, "step not found")
		}
		return util.HandleException(c, 500, "could not delete step", err)
	}
	multilog.Debug("recipes", "deleted step", map[string]interface{}{"id": c.Param("id")})
	return c.NoContent(204)
}

func DeleteStep(id string) error {
	var record types.Step
	if err := database.DB.Select("id").First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrStepNotFound
		}
		return err
	}
	if err := database.DB.Delete(&record).Error; err != nil {
		return fmt.Errorf("delete step: %w", err)
	}
	return nil
}
