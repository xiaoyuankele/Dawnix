package model

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleCode    string         `gorm:"type:varchar(128);not null;unique" json:"role_code"`
	RoleName    string         `gorm:"type:varchar(128);not null" json:"role_name"`
	Description string         `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Role) TableName() string {
	return "auth_roles"
}
