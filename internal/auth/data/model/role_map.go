package model

import (
	"time"

	"gorm.io/datatypes"
)

type RoleMapping struct {
	ID            int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID        int64          `gorm:"not null;index" json:"role_id"`
	Procvider     string         `gorm:"type:varchar(64); not null;index:idx_external,priority:1" json:"provider"`
	ExternlRoleID string         `gorm:"type:varchar(256);not null;index:idx_external,priority:2;uniqueIndex:uk_provider_external" json:"extternal_role_id"`
	ExternalMeta  datatypes.JSON `gorm:"type:jsonb;default:'{}' "json:"external_meta"`
	CreatedAt     time.Time      `json:"created_at"`
}

func (RoleMapping) TableName() string {
	return "auth_role_mapping"
}
