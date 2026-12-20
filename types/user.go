package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string     `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Email     string     `gorm:"uniqueIndex;column:email;type:varchar(255);not null" json:"email"`
	FirstName string     `gorm:"column:first_name;type:varchar(255)" json:"first_name"`
	LastName  string     `gorm:"column:last_name;type:varchar(255)" json:"last_name"`
	FullName  string     `gorm:"column:full_name;type:varchar(255)" json:"full_name"`
	Password  string     `gorm:"column:password;type:varchar(255)" json:"-"`
	Created   time.Time  `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"`
	Updated   time.Time  `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"`
	Roles     []UserRole `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles,omitempty"`
}

func (User) TableName() string { return "users" }

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = cuid.New()
	}
	return nil
}

func (u *User) HasRole(name string) bool {
	for _, ur := range u.Roles {
		if ur.Role != nil && ur.Role.Name == name {
			return true
		}
	}
	return false
}

func (u *User) HasPermission(name string) bool {
	for _, ur := range u.Roles {
		if ur.Role != nil {
			for _, p := range ur.Role.Permissions {
				if p.Name == name {
					return true
				}
			}
		}
	}
	return false
}
