package biz

import (
	"context"
)

// PermissionCheckRepo defines high-level permission-checking operations.
//
// Implementations of this interface may provide caching, TTLs, aggregation,
// or evaluation logic. They should not perform direct persistence — instead
// they typically delegate to the storage `Repo` (see repo.go) to fetch raw
// permission data and enrich or cache it as needed.
//
// Example: `internal/auth/service.PermissionService` implements this
// interface and uses `authBiz.Repo.GetPermissionsByUserID` as the storage
// source while adding an in-memory TTL cache.
// Deprecated: PermissionCheckRepo is kept for backward compatibility. Authorization
// is now enforced by Casbin middleware. Prefer using request-level middleware
// and Casbin policies instead of calling this interface for access control.
//
// This interface may still be useful for administrative or non-request flows
// that need to enumerate user permissions.
type PermissionCheckRepo interface {
	// HasPermission checks whether the given user has the named permission.
	HasPermission(ctx context.Context, userID, permission string) (bool, error)

	// ListUserPermissions returns the (possibly cached) permission list for a user.
	ListUserPermissions(ctx context.Context, userID string) ([]string, error)

	// Note: storage-level method `GetPermissionsByUserID` lives on `Repo`.
}
