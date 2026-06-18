// Package authorization 提供请求级别的权限检查中间件
// 使用 Casbin 引擎根据用户角色和请求路由进行授权决策
// 所有权限校验在请求进入业务代码前完成，业务层不再关心授权问题
package authorization

import (
	"net/http"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
)

// routePerms 存储请求路由到所需权限的映射
// 格式：key="GET /api/v1/task/:id" -> value="workflow.task.detail"
var routePerms = make(map[string]string)

// RegisterRoutePermission 为指定的 HTTP 方法和路径注册所需的权限
//
// 参数：
//   - method: HTTP 方法（GET、POST 等）
//   - fullPath: 完整路径（包含 /api/v1 前缀），支持 Gin 风格的参数占位符（如 :id）
//   - permission: 权限标识符（如 "workflow.task.detail"）
//
// 示例：RegisterRoutePermission("GET", "/api/v1/task/:id", "workflow.task.detail")
func RegisterRoutePermission(method, fullPath, permission string) {
	key := method + " " + fullPath
	routePerms[key] = permission
}

// Middleware 返回一个 Gin 中间件函数，用于在请求进入业务处理前进行权限校验
//
// 工作流程：
//  1. 根据当前请求的 HTTP 方法和路径查找是否有注册的权限要求
//  2. 如果路由未注册权限要求，则直接放行（允许任意访问）//路由可以先不注册权限要求，那就会自动放行
//  3. 如果路由有权限要求，从 Gin context 中获取用户 ID（由 JWT 中间件注入）
//  4. 调用 Casbin Enforce() 检查用户是否拥有所需权限
//     - Casbin 会检查: 用户 -> 角色 -> 权限 的关联链
//  5. 根据检查结果决定是否放行请求或返回 403 Forbidden
//
// 参数：
//   - e: Casbin enforcer 实例，包含已加载的策略数据
//
// 依赖：
//   - JWT 中间件必须在此中间件之前运行，以注入 "uid" 到 context 中

// 请求 → 执行匿名函数 → 鉴权 → c.Next()
func Middleware(e *casbin.Enforcer) gin.HandlerFunc { //
	return func(c *gin.Context) { //这是匿名函数的写法吗？
		// 获取当前请求的完整路径
		fullPath := c.FullPath()
		if fullPath == "" {
			fullPath = c.Request.URL.Path
		}

		// 组合 Method + Path 作为查询键
		key := c.Request.Method + " " + fullPath
		perm, ok := routePerms[key]

		// 如果路由未注册权限要求，直接放行
		if !ok || perm == "" {
			c.Next()
			return
		}

		// 从 context 中提取用户 ID（由 JWT 中间件设置）
		uidVal, exists := c.Get("uid")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing user id"})
			return
		}
		uid, ok := uidVal.(string)
		if !ok || uid == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
			return
		}

		// 使用 Casbin 检查用户是否拥有所需权限
		// Enforce 参数: (subject, object, action)
		// 其中 subject 为用户ID，object 为权限码，action 为通配符 "*"
		allowed, err := e.Enforce(uid, perm, "*")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "authorization check failed"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}

		// 权限校验通过，继续处理请求
		c.Next() //让请求继续往下走，直到最后的处理函数
	}
}
