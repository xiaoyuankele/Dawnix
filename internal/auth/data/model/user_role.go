package model

import (
    "time"
    "gorm.io/gorm"
)
//结构体没有设定对应账号名字看起来不是很方便！
type UserRole struct {
    ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
    UserID    string         `gorm:"type:varchar(64);not null;index:idx_user_role,priority:1" json:"user_id"`
    RoleID    int64          `gorm:"not null;index:idx_user_role,priority:2" json:"role_id"`
    CreatedAt time.Time      `json:"created_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (UserRole) TableName() string { return "auth_user_role" }

