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

type CreateLessonRequest struct {
	Slug            string `json:"slug" validate:"required,max=255"`
	Position        int64  `json:"position" validate:"min=0"`
	Title           string `json:"title" validate:"required,max=255"`
	Body            string `json:"body" validate:"max=50000"`
	Takeaway        string `json:"takeaway" validate:"max=2000"`
	Exercise        string `json:"exercise" validate:"max=4000"`
	DurationMinutes int64  `json:"duration_minutes" validate:"min=0"`
}

func CreateLessonHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req CreateLessonRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := CreateLesson(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			return c.JSON(404, "course not found")
		}
		return util.HandleException(c, 500, "could not create lesson", err)
	}
	multilog.Debug("academy", "created lesson", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func CreateLesson(parentID string, req CreateLessonRequest) (*types.Lesson, error) {
	var parent types.Course
	if err := database.DB.Select("id").First(&parent, "id = ?", parentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}
	record := types.Lesson{
		Slug:            req.Slug,
		Position:        req.Position,
		Title:           req.Title,
		Body:            req.Body,
		Takeaway:        req.Takeaway,
		Exercise:        req.Exercise,
		DurationMinutes: req.DurationMinutes,
		CourseID:        parentID,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create lesson: %w", err)
	}
	return &record, nil
}

type UpdateLessonRequest struct {
	Slug            *string `json:"slug" validate:"omitempty,max=255"`
	Position        *int64  `json:"position" validate:"omitempty,min=0"`
	Title           *string `json:"title" validate:"omitempty,max=255"`
	Body            *string `json:"body" validate:"omitempty,max=50000"`
	Takeaway        *string `json:"takeaway" validate:"omitempty,max=2000"`
	Exercise        *string `json:"exercise" validate:"omitempty,max=4000"`
	DurationMinutes *int64  `json:"duration_minutes" validate:"omitempty,min=0"`
}

func UpdateLessonHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	var req UpdateLessonRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	record, err := UpdateLesson(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrLessonNotFound) {
			return c.JSON(404, "lesson not found")
		}
		return util.HandleException(c, 500, "could not update lesson", err)
	}
	multilog.Debug("academy", "updated lesson", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func UpdateLesson(id string, req UpdateLessonRequest) (*types.Lesson, error) {
	var record types.Lesson
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLessonNotFound
		}
		return nil, err
	}
	updates := make(map[string]interface{})
	if req.Slug != nil {
		updates["slug"] = *req.Slug
	}
	if req.Position != nil {
		updates["position"] = *req.Position
	}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.Takeaway != nil {
		updates["takeaway"] = *req.Takeaway
	}
	if req.Exercise != nil {
		updates["exercise"] = *req.Exercise
	}
	if req.DurationMinutes != nil {
		updates["duration_minutes"] = *req.DurationMinutes
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update lesson: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}

func DeleteLessonHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	err := DeleteLesson(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrLessonNotFound) {
			return c.JSON(404, "lesson not found")
		}
		return util.HandleException(c, 500, "could not delete lesson", err)
	}
	multilog.Debug("academy", "deleted lesson", map[string]interface{}{"id": c.Param("id")})
	return c.NoContent(204)
}

func DeleteLesson(id string) error {
	var record types.Lesson
	if err := database.DB.Select("id").First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLessonNotFound
		}
		return err
	}
	if err := database.DB.Delete(&record).Error; err != nil {
		return fmt.Errorf("delete lesson: %w", err)
	}
	return nil
}
