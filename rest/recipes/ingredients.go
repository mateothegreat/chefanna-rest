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

type CreateIngredientRequest struct {
	Position int64   `json:"position" validate:"min=0"`
	Quantity float64 `json:"quantity" validate:"min=0"`
	Unit     string  `json:"unit" validate:"max=32"`
	Name     string  `json:"name" validate:"required,max=255"`
	Note     string  `json:"note" validate:"max=255"`
}

func CreateIngredientHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req CreateIngredientRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := CreateIngredient(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrRecipeNotFound) {
			return c.JSON(404, "recipe not found")
		}
		return util.HandleException(c, 500, "could not create ingredient", err)
	}
	multilog.Debug("recipes", "created ingredient", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func CreateIngredient(parentID string, req CreateIngredientRequest) (*types.Ingredient, error) {
	var parent types.Recipe
	if err := database.DB.Select("id").First(&parent, "id = ?", parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecipeNotFound
		}
		return nil, err
	}
	record := types.Ingredient{
		Position: req.Position,
		Quantity: req.Quantity,
		Unit:     req.Unit,
		Name:     req.Name,
		Note:     req.Note,
		RecipeID: parentID,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create ingredient: %w", err)
	}
	return &record, nil
}

type UpdateIngredientRequest struct {
	Position *int64   `json:"position" validate:"omitempty,min=0"`
	Quantity *float64 `json:"quantity" validate:"omitempty,min=0"`
	Unit     *string  `json:"unit" validate:"omitempty,max=32"`
	Name     *string  `json:"name" validate:"omitempty,max=255"`
	Note     *string  `json:"note" validate:"omitempty,max=255"`
}

func UpdateIngredientHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req UpdateIngredientRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := UpdateIngredient(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrIngredientNotFound) {
			return c.JSON(404, "ingredient not found")
		}
		return util.HandleException(c, 500, "could not update ingredient", err)
	}
	multilog.Debug("recipes", "updated ingredient", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func UpdateIngredient(id string, req UpdateIngredientRequest) (*types.Ingredient, error) {
	var record types.Ingredient
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrIngredientNotFound
		}
		return nil, err
	}
	updates := make(map[string]interface{})
	if req.Position != nil {
		updates["position"] = *req.Position
	}
	if req.Quantity != nil {
		updates["quantity"] = *req.Quantity
	}
	if req.Unit != nil {
		updates["unit"] = *req.Unit
	}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Note != nil {
		updates["note"] = *req.Note
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update ingredient: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}

func DeleteIngredientHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	err := DeleteIngredient(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrIngredientNotFound) {
			return c.JSON(404, "ingredient not found")
		}
		return util.HandleException(c, 500, "could not delete ingredient", err)
	}
	multilog.Debug("recipes", "deleted ingredient", map[string]interface{}{"id": c.Param("id")})
	return c.NoContent(204)
}

func DeleteIngredient(id string) error {
	var record types.Ingredient
	if err := database.DB.Select("id").First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrIngredientNotFound
		}
		return err
	}
	if err := database.DB.Delete(&record).Error; err != nil {
		return fmt.Errorf("delete ingredient: %w", err)
	}
	return nil
}
