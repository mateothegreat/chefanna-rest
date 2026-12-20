package academy

import (
	"errors"
	"fmt"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ChangeStatusCourseRequest struct {
	Status      types.CourseStatus `json:"status" validate:"required"`
	Description string             `json:"description" validate:"max=255"`
}

func ChangeStatusCourseHandler(c *echo.Context) error {
	var req ChangeStatusCourseRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}
	if !req.Status.Valid() {
		return c.JSON(400, "invalid status value")
	}

	record, err := ChangeStatusCourse(c.Param("id"), req.Status)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			return c.JSON(404, "course not found")
		}
		if strings.HasPrefix(err.Error(), "invalid status transition") {
			return c.JSON(409, err.Error())
		}
		return util.HandleException(c, 500, "could not change status", err)
	}
	return c.JSON(200, record)
}

func ChangeStatusCourse(id string, to types.CourseStatus) (*types.Course, error) {
	var record types.Course
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&record, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCourseNotFound
			}
			return err
		}
		if record.Status == to {
			return nil
		}
		if !record.Status.CanTransition(to) {
			return fmt.Errorf("invalid status transition: %s -> %s", record.Status, to)
		}
		if err := tx.Model(&record).Update("status", to).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}
