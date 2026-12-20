package blog

import (
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
)

type CreateRequest struct {
	Slug        string             `json:"slug" validate:"required,max=255"`
	Title       string             `json:"title" validate:"required,max=255"`
	Excerpt     string             `json:"excerpt" validate:"max=2000"`
	Body        string             `json:"body" validate:"required,max=100000"`
	Category    types.PostCategory `json:"category" validate:"required"`
	Tags        string             `json:"tags" validate:"max=255"`
	Cover       string             `json:"cover" validate:"max=500"`
	ReadMinutes int64              `json:"read_minutes" validate:"min=0"`
	Author      string             `json:"author" validate:"max=255"`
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

	if !req.Category.Valid() {
		return c.JSON(400, "invalid category value")
	}

	record, err := Create(req, session.User.ID)
	if err != nil {
		return util.HandleException(c, 500, "could not create post", err)
	}
	multilog.Debug("blog", "created post", map[string]interface{}{"id": record.ID})
	return c.JSON(201, record)
}

func Create(req CreateRequest, ownerID string) (*types.Post, error) {
	record := types.Post{
		Slug:        req.Slug,
		Title:       req.Title,
		Excerpt:     req.Excerpt,
		Body:        req.Body,
		Category:    req.Category,
		Tags:        req.Tags,
		Cover:       req.Cover,
		ReadMinutes: req.ReadMinutes,
		Author:      req.Author,
		AuthorID:    ownerID,
	}
	if err := database.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("create post: %w", err)
	}
	return &record, nil
}
