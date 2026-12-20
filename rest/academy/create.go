package academy

import (
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
)

type CreateRequest struct {
	Slug            string            `json:"slug" validate:"required,max=255"`
	Title           string            `json:"title" validate:"required,max=255"`
	Summary         string            `json:"summary" validate:"max=2000"`
	Level           types.CourseLevel `json:"level" validate:"required"`
	Topic           string            `json:"topic" validate:"max=64"`
	DurationMinutes int64             `json:"duration_minutes" validate:"min=0"`
	Image           string            `json:"image" validate:"max=500"`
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

	if !req.Level.Valid() {
		return c.JSON(400, "invalid level value")
	}

	record, err := Create(req)
	if err != nil {
		return util.HandleException(c, 500, "could not create course", err)
	}
	multilog.Debug("academy", "created course", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func Create(req CreateRequest) (*types.Course, error) {
	record := types.Course{
		Slug:            req.Slug,
		Title:           req.Title,
		Summary:         req.Summary,
		Level:           req.Level,
		Topic:           req.Topic,
		DurationMinutes: req.DurationMinutes,
		Image:           req.Image,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create course: %w", err)
	}
	return &record, nil
}
