package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Step struct {
	ID           string `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	RecipeID     string `gorm:"index;column:recipe_id;type:varchar(255);not null" json:"recipe_id"`
	Position     int64  `gorm:"column:position;type:bigint" json:"position"`
	Text         string `gorm:"column:text;type:text;not null" json:"text"`
	TimerSeconds int64  `gorm:"column:timer_seconds;type:bigint" json:"timer_seconds"`
}

func (Step) TableName() string { return "steps" }

func (s *Step) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = cuid.New()
	}
	return nil
}
