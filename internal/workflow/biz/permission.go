package biz

import (
	"context"
)

type PermissionChecker interface {
	HasPermission(ctx context.Context, userID string, permission string) (bool, error)
	ListUserPermissions(ctx context.Context, userID string) ([]string, error)
}

//接入飞书
// type ExternalRoleSource interface {
//     ListUserRoles(ctx context.Context, externalUserID string) ([]ExternalRole, error)
// }
