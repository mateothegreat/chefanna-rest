package academy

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
	Slug            *string            `json:"slug" validate:"omitempty,max=255"`
	Title           *string            `json:"title" validate:"omitempty,max=255"`
	Summary         *string            `json:"summary" validate:"omitempty,max=2000"`
	Level           *types.CourseLevel `json:"level" validate:"omitempty"`
	Topic           *string            `json:"topic" validate:"omitempty,max=64"`
	DurationMinutes *int64             `json:"duration_minutes" validate:"omitempty,min=0"`
	Image           *string            `json:"image" validate:"omitempty,max=500"`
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

	if req.Level != nil && !req.Level.Valid() {
		return c.JSON(400, "invalid level value")
	}

	record, err := Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			return c.JSON(404, "course not found")
		}
		return util.HandleException(c, 500, "could not update course", err)
	}
	multilog.Debug("academy", "updated course", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func Update(id string, req UpdateRequest) (*types.Course, error) {
	var record types.Course
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCourseNotFound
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
	if req.Level != nil {
		updates["level"] = *req.Level
	}
	if req.Topic != nil {
		updates["topic"] = *req.Topic
	}
	if req.DurationMinutes != nil {
		updates["duration_minutes"] = *req.DurationMinutes
	}
	if req.Image != nil {
		updates["image"] = *req.Image
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update course: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}
