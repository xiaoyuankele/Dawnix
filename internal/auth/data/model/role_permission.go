package model

import (
    "time"
    "gorm.io/gorm"
)

type RolePermission struct {
    ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
    RoleID       int64          `gorm:"not null;index:idx_role_perm,priority:1" json:"role_id"`
    PermissionID int64          `gorm:"not null;index:idx_role_perm,priority:2" json:"permission_id"`
    CreatedAt    time.Time      `json:"created_at"`
    DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (RolePermission) TableName() string { return "auth_role_permission" }

