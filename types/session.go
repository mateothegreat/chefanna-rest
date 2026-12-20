package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Session struct {
	ID      string    `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Created time.Time `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated time.Time `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`
	UserID  string    `gorm:"column:user_id;type:varchar(255);not null;index" json:"user_id"`
	User    *User     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
}

func (Session) TableName() string { return "sessions" }

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = cuid.New()
	}
	return nil
}
