// Package authorization (路由注册部分)
package authorization

// RegisterAllRoutePermissions 在应用启动时被调用，一次性注册所有路由对应的权限要求
//
// 设计理由：
//   - 将路由-权限映射集中在一个地方，避免在各个 handler 中分散注册
//   - 便于维护和审计整个应用的权限配置
//   - 添加新的权限控制端点时，只需在这里添加一行注册语句
//
// 使用场景：
//   - 应用启动阶段，在路由构建前调用此函数
//   - 新增受保护的 API 端点时，添加对应的 RegisterRoutePermission 调用
func RegisterAllRoutePermissions() {
    // workflow - task
    RegisterRoutePermission("GET", "/api/v1/task/:id", "workflow.task.detail")
    RegisterRoutePermission("GET", "/api/v1/task/list", "workflow.task.list")
    RegisterRoutePermission("POST", "/api/v1/task/complete/:id", "workflow.task.complete")

    // workflow - process definition
    RegisterRoutePermission("POST", "/api/v1/definition/create", "workflow.definition.create")
    RegisterRoutePermission("GET", "/api/v1/definition/list", "workflow.definition.list")
    RegisterRoutePermission("GET", "/api/v1/definition/:id", "workflow.definition.detail")
    RegisterRoutePermission("POST", "/api/v1/definition/update", "workflow.definition.update")
    RegisterRoutePermission("POST", "/api/v1/definition/delete/:id", "workflow.definition.delete")

    // workflow - instance
    RegisterRoutePermission("POST", "/api/v1/instance/create", "workflow.instance.create")
    RegisterRoutePermission("GET", "/api/v1/instance/list", "workflow.instance.list")
    RegisterRoutePermission("GET", "/api/v1/instance/:id", "workflow.instance.detail")
    RegisterRoutePermission("POST", "/api/v1/instance/delete/:id", "workflow.instance.delete")
}
