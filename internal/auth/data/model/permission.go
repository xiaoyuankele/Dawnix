package model

import (
    "time"
    "gorm.io/gorm"
)

type Permission struct {
    ID             int64          `gorm:"primaryKey;autoIncrement" json:"id"`
    PermissionCode string         `gorm:"type:varchar(256);not null;uniqueIndex" json:"permission_code"`
    PermissionName string         `gorm:"type:varchar(128);not null" json:"permission_name"`
    Resource       string         `gorm:"type:varchar(128)" json:"resource"`
    Action         string         `gorm:"type:varchar(64)" json:"action"`
    Description    string         `gorm:"type:text" json:"description"`
    Status         string         `gorm:"type:varchar(32);not null;default:'ACTIVE';index" json:"status"`
    CreatedAt      time.Time      `json:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at"`
    DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Permission) TableName() string { return "auth_permission" }

