package biz

import (
	"context"
)

// Repo is the data-access interface for authentication-related persistence.
//
// Keep this interface focused on storage-level operations (CRUD and queries).
// Higher-level business behavior such as caching, permission checks, or
// aggregation should live in service-layer interfaces/implementations
// (for example, `PermissionCheckRepo` / `PermissionService`).
//
// `GetPermissionsByUserID` returns raw permission identifiers associated
// with a user; it is a storage concern and does not perform business
// caching or policy evaluation.
type Repo interface {
	GetUserByID(ctx context.Context, userID string) (*User, error)
	SearchActiveUsers(ctx context.Context, keyword string, limit int) ([]*User, error)
	GetIdentityByProviderAndSub(ctx context.Context, provider string, providerSub string) (*AuthIdentity, error)
	CreateUserAndIdentity(ctx context.Context, user *User, identity *AuthIdentity) error
	UpdateIdentityLastLogin(ctx context.Context, id int64, loginAtUnix int64) error
	// 权限相关的数据访问 这个接口并没有被调用 2026.5.8 这个方法放这里对吗？
	GetPermissionsByUserID(ctx context.Context, userID string) ([]string, error)
}
