package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type CourseLevel string

const (
	CourseLevelBeginner     CourseLevel = "BEGINNER"
	CourseLevelIntermediate CourseLevel = "INTERMEDIATE"
	CourseLevelAdvanced     CourseLevel = "ADVANCED"
)

func (c CourseLevel) Valid() bool {
	switch c {
	case CourseLevelBeginner, CourseLevelIntermediate, CourseLevelAdvanced:
		return true
	}
	return false
}

type CourseStatus string

const (
	CourseStatusDraft     CourseStatus = "DRAFT"
	CourseStatusPublished CourseStatus = "PUBLISHED"
	CourseStatusArchived  CourseStatus = "ARCHIVED"
)

func (c CourseStatus) Valid() bool {
	switch c {
	case CourseStatusDraft, CourseStatusPublished, CourseStatusArchived:
		return true
	}
	return false
}

var CourseStatusTransitions = map[CourseStatus][]CourseStatus{
	CourseStatusDraft:     {CourseStatusPublished},
	CourseStatusPublished: {CourseStatusDraft, CourseStatusArchived},
}

func (c CourseStatus) CanTransition(to CourseStatus) bool {
	allowed, ok := CourseStatusTransitions[c]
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

type Course struct {
	ID              string       `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Slug            string       `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"`
	Title           string       `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Summary         string       `gorm:"column:summary;type:text" json:"summary"`
	Level           CourseLevel  `gorm:"index;column:level;type:varchar(32);not null" json:"level"`
	Topic           string       `gorm:"index;column:topic;type:varchar(64)" json:"topic"`
	DurationMinutes int64        `gorm:"column:duration_minutes;type:bigint" json:"duration_minutes"`
	Image           string       `gorm:"column:image;type:varchar(500)" json:"image"`
	Status          CourseStatus `gorm:"index;column:status;type:varchar(32);not null" json:"status"`
	Created         time.Time    `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated         time.Time    `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`

	Lessons []Lesson `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"lessons,omitempty"`
}

func (Course) TableName() string { return "courses" }

func (c *Course) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = cuid.New()
	}
	if c.Status == "" {
		c.Status = CourseStatusDraft
	}
	return nil
}
