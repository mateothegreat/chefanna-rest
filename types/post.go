package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type PostCategory string

const (
	PostCategoryTechniques       PostCategory = "TECHNIQUES"
	PostCategoryIngredients      PostCategory = "INGREDIENTS"
	PostCategoryKitchenEquipment PostCategory = "KITCHEN-EQUIPMENT"
	PostCategoryTroubleshooting  PostCategory = "TROUBLESHOOTING"
)

func (p PostCategory) Valid() bool {
	switch p {
	case PostCategoryTechniques, PostCategoryIngredients, PostCategoryKitchenEquipment, PostCategoryTroubleshooting:
		return true
	}
	return false
}

type PostStatus string

const (
	PostStatusDraft     PostStatus = "DRAFT"
	PostStatusPublished PostStatus = "PUBLISHED"
	PostStatusArchived  PostStatus = "ARCHIVED"
)

func (p PostStatus) Valid() bool {
	switch p {
	case PostStatusDraft, PostStatusPublished, PostStatusArchived:
		return true
	}
	return false
}

var PostStatusTransitions = map[PostStatus][]PostStatus{
	PostStatusDraft:     {PostStatusPublished},
	PostStatusPublished: {PostStatusDraft, PostStatusArchived},
}

func (p PostStatus) CanTransition(to PostStatus) bool {
	allowed, ok := PostStatusTransitions[p]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

type Post struct {
	ID          string       `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Slug        string       `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"`
	Title       string       `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Excerpt     string       `gorm:"column:excerpt;type:text" json:"excerpt"`
	Body        string       `gorm:"column:body;type:text" json:"body"`
	Category    PostCategory `gorm:"index;column:category;type:varchar(32);not null" json:"category"`
	Tags        string       `gorm:"column:tags;type:varchar(255)" json:"tags"`
	Cover       string       `gorm:"column:cover;type:varchar(500)" json:"cover"`
	ReadMinutes int64        `gorm:"column:read_minutes;type:bigint" json:"read_minutes"`
	Author      string       `gorm:"column:author;type:varchar(255)" json:"author"`
	AuthorID    string       `gorm:"index;column:author_id;type:varchar(255)" json:"-"`
	Status      PostStatus   `gorm:"index;column:status;type:varchar(32);not null" json:"status"`
	Created     time.Time    `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated     time.Time    `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`
}

func (Post) TableName() string { return "posts" }

func (p *Post) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = cuid.New()
	}
	if p.Status == "" {
		p.Status = PostStatusDraft
	}
	return nil
}
