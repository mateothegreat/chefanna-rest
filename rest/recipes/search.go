package recipes

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
)

func SearchHandler(c *echo.Context) error {

	records, err := Search(c.QueryParam("terms"), c.QueryParam("sort"), c.QueryParam("size"))
	if err != nil {
		return util.HandleException(c, 500, "could not search recipe", err)
	}
	multilog.Debug("recipes", "searched recipe", map[string]interface{}{"count": len(records)})
	if len(records) == 0 {
		return c.JSON(200, []types.Recipe{})
	}
	return c.JSON(200, records)
}

func Search(terms, sort, sizeParam string) ([]types.Recipe, error) {
	size := 24
	if sizeParam != "" {
		fmt.Sscanf(sizeParam, "%d", &size)
		if size < 1 || size > 100 {
			size = 24
		}
	}
	q := database.DB.Limit(size)
	if sort == "asc" {
		q = q.Order("title asc")
	} else if sort == "desc" {
		q = q.Order("title desc")
	} else {
		q = q.Order("title asc")
	}
	if terms != "" {
		like := "%" + strings.ToLower(terms) + "%"
		q = q.Where("LOWER(title) LIKE ? OR LOWER(summary) LIKE ? OR LOWER(slug) LIKE ? OR LOWER(category) LIKE ? OR LOWER(tags) LIKE ?", like, like, like, like, like)
	}
	var records []types.Recipe
	if err := q.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("search recipe: %w", err)
	}
	return records, nil
}
