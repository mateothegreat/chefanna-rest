package blog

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
		if errors.Is(err, ErrPostNotFound) {
			return c.JSON(404, "post not found")
		}
		return util.HandleException(c, 500, "could not get post", err)
	}
	return c.JSON(200, record)
}

func Get(id string) (*types.Post, error) {
	var record types.Post
	q := database.DB
	if err := q.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return &record, nil
}
