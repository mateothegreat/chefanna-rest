package recipes

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"gorm.io/gorm"
)

func GetHandler(c *echo.Context) error {

	record, err := Get(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrRecipeNotFound) {
			return c.JSON(404, "recipe not found")
		}
		return util.HandleException(c, 500, "could not get recipe", err)
	}
	return c.JSON(200, record)
}

func Get(id string) (*types.Recipe, error) {
	var record types.Recipe
	q := database.DB
	if err := q.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecipeNotFound
		}
		return nil, err
	}
	return &record, nil
}
