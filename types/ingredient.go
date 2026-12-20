package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Ingredient struct {
	ID       string  `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	RecipeID string  `gorm:"index;column:recipe_id;type:varchar(255);not null" json:"recipe_id"`
	Position int64   `gorm:"column:position;type:bigint" json:"position"`
	Quantity float64 `gorm:"column:quantity;type:double precision" json:"quantity"`
	Unit     string  `gorm:"column:unit;type:varchar(32)" json:"unit"`
	Name     string  `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Note     string  `gorm:"column:note;type:varchar(255)" json:"note"`
}

func (Ingredient) TableName() string { return "ingredients" }

func (i *Ingredient) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = cuid.New()
	}
	return nil
}
