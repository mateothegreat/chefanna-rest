package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Lesson struct {
	ID              string `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	CourseID        string `gorm:"index;column:course_id;type:varchar(255);not null" json:"course_id"`
	Slug            string `gorm:"index;column:slug;type:varchar(255);not null" json:"slug"`
	Position        int64  `gorm:"column:position;type:bigint" json:"position"`
	Title           string `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Body            string `gorm:"column:body;type:text" json:"body"`
	Takeaway        string `gorm:"column:takeaway;type:text" json:"takeaway"`
	Exercise        string `gorm:"column:exercise;type:text" json:"exercise"`
	DurationMinutes int64  `gorm:"column:duration_minutes;type:bigint" json:"duration_minutes"`
}

func (Lesson) TableName() string { return "lessons" }

func (l *Lesson) BeforeCreate(tx *gorm.DB) error {
	if l.ID == "" {
		l.ID = cuid.New()
	}
	return nil
}
