package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Role struct {
	ID          string       `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Name        string       `gorm:"uniqueIndex;column:name;type:varchar(255);not null" json:"name"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

func (Role) TableName() string { return "roles" }

func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = cuid.New()
	}
	return nil
}

type Permission struct {
	ID   string `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"`
	Name string `gorm:"uniqueIndex;column:name;type:varchar(255);not null" json:"name"`
}

func (Permission) TableName() string { return "permissions" }

func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = cuid.New()
	}
	return nil
}

type UserRole struct {
	UserID string `gorm:"primaryKey;column:user_id;type:varchar(255)" json:"user_id"`
	RoleID string `gorm:"primaryKey;column:role_id;type:varchar(255)" json:"role_id"`
	Role   *Role  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"role,omitempty"`
}

func (UserRole) TableName() string { return "user_roles" }
