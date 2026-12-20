package blog

import (
	"errors"
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/chefanna-rest/database"
	"github.com/mateothegreat/chefanna-rest/rbac"
	"github.com/mateothegreat/chefanna-rest/util"
	types "github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
	"gorm.io/gorm"
)

type UpdateRequest struct {
	Slug        *string             `json:"slug" validate:"omitempty,max=255"`
	Title       *string             `json:"title" validate:"omitempty,max=255"`
	Excerpt     *string             `json:"excerpt" validate:"omitempty,max=2000"`
	Body        *string             `json:"body" validate:"omitempty,max=100000"`
	Category    *types.PostCategory `json:"category" validate:"omitempty"`
	Tags        *string             `json:"tags" validate:"omitempty,max=255"`
	Cover       *string             `json:"cover" validate:"omitempty,max=500"`
	ReadMinutes *int64              `json:"read_minutes" validate:"omitempty,min=0"`
	Author      *string             `json:"author" validate:"omitempty,max=255"`
}

func UpdateHandler(c *echo.Context) error {
	session, ok := c.Get("session").(*types.Session)
	if !ok || session.User == nil {
		return c.JSON(401, "invalid or expired session")
	}

	record, err := Get(c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			return c.JSON(404, "post not found")
		}
		return util.HandleException(c, 500, "could not update post", err)
	}
	if record.AuthorID != session.User.ID && !rbac.HasAnyRole(c, rbac.RoleEditor, rbac.RoleAdmin) {
		return c.JSON(403, "only the post owner or a editor can update")
	}

	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return util.HandleException(c, 400, "invalid body", err)
	}
	if err := util.GetValidator().Struct(&req); err != nil {
		return util.HandleException(c, 400, "validation failed", err)
	}

	if req.Category != nil && !req.Category.Valid() {
		return c.JSON(400, "invalid category value")
	}

	record, err = Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			return c.JSON(404, "post not found")
		}
		return util.HandleException(c, 500, "could not update post", err)
	}
	multilog.Debug("blog", "updated post", map[string]interface{}{"id": record.ID})
	return c.JSON(200, record)
}

func Update(id string, req UpdateRequest) (*types.Post, error) {
	var record types.Post
	if err := database.DB.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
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
	if req.Excerpt != nil {
		updates["excerpt"] = *req.Excerpt
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Tags != nil {
		updates["tags"] = *req.Tags
	}
	if req.Cover != nil {
		updates["cover"] = *req.Cover
	}
	if req.ReadMinutes != nil {
		updates["read_minutes"] = *req.ReadMinutes
	}
	if req.Author != nil {
		updates["author"] = *req.Author
	}
	if len(updates) > 0 {
		if err := database.DB.Model(&record).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("update post: %w", err)
		}
	}
	database.DB.First(&record, "id = ?", id)
	return &record, nil
}
