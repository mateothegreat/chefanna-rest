package blog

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

func DeleteHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	err := Delete(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			return c.JSON(404, "post not found")
		}
		return util.HandleException(c, 500, "could not delete post", err)
	}
	multilog.Debug("blog", "deleted post", map[string]interface{}{"id": c.Param("id")})
	return c.NoContent(204)
}

func Delete(id string) error {
	var record types.Post
	if err := database.DB.Select("id").First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return err
	}
	if err := database.DB.Delete(&record).Error; err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	return nil
}
