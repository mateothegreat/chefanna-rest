package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type RecipeCategory string

const (
	RecipeCategoryMains     RecipeCategory = "MAINS"
	RecipeCategorySoups     RecipeCategory = "SOUPS"
	RecipeCategoryPasta     RecipeCategory = "PASTA"
	RecipeCategorySides     RecipeCategory = "SIDES"
	RecipeCategoryBreakfast RecipeCategory = "BREAKFAST"
	RecipeCategoryDesserts  RecipeCategory = "DESSERTS"
)

func (r RecipeCategory) Valid() bool {
	switch r {
	case RecipeCategoryMains, RecipeCategorySoups, RecipeCategoryPasta, RecipeCategorySides, RecipeCategoryBreakfast, RecipeCategoryDesserts:
		return true
	}
	return false
}

type RecipeDifficulty string

const (
	RecipeDifficultyEasy     RecipeDifficulty = "EASY"
	RecipeDifficultyMedium   RecipeDifficulty = "MEDIUM"
	RecipeDifficultyAdvanced RecipeDifficulty = "ADVANCED"
)

func (r RecipeDifficulty) Valid() bool {
	switch r {
	case RecipeDifficultyEasy, RecipeDifficultyMedium, RecipeDifficultyAdvanced:
		return true
	}
	return false
}

type RecipeStatus string

const (
	RecipeStatusDraft     RecipeStatus = "DRAFT"
	RecipeStatusPublished RecipeStatus = "PUBLISHED"
	RecipeStatusArchived  RecipeStatus = "ARCHIVED"
)

func (r RecipeStatus) Valid() bool {
	switch r {
	case RecipeStatusDraft, RecipeStatusPublished, RecipeStatusArchived:
		return true
	}
	return false
}

var RecipeStatusTransitions = map[RecipeStatus][]RecipeStatus{
	RecipeStatusDraft:     {RecipeStatusPublished},
	RecipeStatusPublished: {RecipeStatusDraft, RecipeStatusArchived},
}

func (r RecipeStatus) CanTransition(to RecipeStatus) bool {
	allowed, ok := RecipeStatusTransitions[r]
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

type Recipe struct {
	ID          string           `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Slug        string           `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"`
	Title       string           `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Summary     string           `gorm:"column:summary;type:text" json:"summary"`
	Category    RecipeCategory   `gorm:"index;column:category;type:varchar(32);not null" json:"category"`
	Difficulty  RecipeDifficulty `gorm:"index;column:difficulty;type:varchar(32);not null" json:"difficulty"`
	Tags        string           `gorm:"column:tags;type:varchar(255)" json:"tags"`
	PrepMinutes int64            `gorm:"column:prep_minutes;type:bigint" json:"prep_minutes"`
	CookMinutes int64            `gorm:"column:cook_minutes;type:bigint" json:"cook_minutes"`
	Servings    int64            `gorm:"column:servings;type:bigint" json:"servings"`
	Image       string           `gorm:"column:image;type:varchar(500)" json:"image"`
	Status      RecipeStatus     `gorm:"index;column:status;type:varchar(32);not null" json:"status"`
	Created     time.Time        `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated     time.Time        `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`

	Ingredients []Ingredient `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"ingredients,omitempty"`
	Steps       []Step       `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"steps,omitempty"`
}

func (Recipe) TableName() string { return "recipes" }

func (r *Recipe) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = cuid.New()
	}
	if r.Status == "" {
		r.Status = RecipeStatusDraft
	}
	return nil
}
