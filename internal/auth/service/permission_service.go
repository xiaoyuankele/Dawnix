package service

import (
	"context"
	"sync"
	"time"

	authBiz "github.com/hobbyGG/Dawnix/internal/auth/biz"
)

type cacheEntry struct {
    perms   []string
    expires time.Time
}

// PermissionService implements authBiz.PermissionCheckRepo.
//
// Responsibilities:
// - Use a storage `authBiz.Repo` to fetch raw permission data (`GetPermissionsByUserID`).
// - Provide higher-level behavior such as an in-memory TTL cache and
//   convenience helpers (`HasPermission`).
//
// Rationale: keeping caching/business logic here preserves the `Repo`
// interface as a thin storage abstraction and avoids mixing concerns.
// ============================================================
// 注意：PermissionService 已被弃用
// ============================================================
// 原用途：在业务层内部进行权限检查（缓存 + TTL）
// 现状态：权限检查已移至 Casbin 中间件（请求入口）
//
// 保留原因：
//   1. 后向兼容性：如果有旧代码直接调用此 service，不会立即崩溃
//   2. 管理场景：管理员工具可能需要枚举用户权限列表（非请求认证）
//   3. 平滑迁移：允许渐进式重构而不是一刀切的修改
//
// 新代码应该：
//   - 不要直接使用此 service 进行请求级权限检查
//   - 依赖 Casbin 中间件完成入口层权限验证
//   - 业务层代码无需感知权限问题
//
// Deprecated: 使用 internal/auth/authorization 中的 Middleware 替代
type PermissionService struct {
    repo  authBiz.Repo
    ttl   time.Duration
    mu    sync.RWMutex
    cache map[string]cacheEntry
}

// NewPermissionService returns an implementation of authBiz.PermissionCheckRepo.
// Pass ttl=0 to disable the in-memory cache.
func NewPermissionService(repo authBiz.Repo, ttl time.Duration) authBiz.PermissionCheckRepo {
    return &PermissionService{
        repo:  repo,
        ttl:   ttl,
        cache: make(map[string]cacheEntry),
    }
}

func (s *PermissionService) ListUserPermissions(ctx context.Context, userID string) ([]string, error) {
    if s.ttl > 0 {
        s.mu.RLock()
        e, ok := s.cache[userID]
        s.mu.RUnlock()
        if ok && time.Now().Before(e.expires) {
            return append([]string(nil), e.perms...), nil
        }
    }
    // Delegate to storage repo for authoritative permission data.
    perms, err := s.repo.GetPermissionsByUserID(ctx, userID) //这一步调用了下一层repo.go的方法
    if err != nil {
        return nil, err
    }

    if s.ttl > 0 {
        s.mu.Lock()
        s.cache[userID] = cacheEntry{perms: append([]string(nil), perms...), expires: time.Now().Add(s.ttl)}
        s.mu.Unlock()
    }
    return perms, nil
}

func (s *PermissionService) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
    perms, err := s.ListUserPermissions(ctx, userID)
    if err != nil {
        return false, err
    }
    for _, p := range perms {
        if p == permission {
            return true, nil
        }
    }
    return false, nil
}

// InvalidateUser clears the in-memory cache for a specific user.
func (s *PermissionService) InvalidateUser(userID string) {
    if s.ttl == 0 {
        return
    }
    s.mu.Lock()
    delete(s.cache, userID)
    s.mu.Unlock()
}
