Auth 接口与职责说明

概述

本文件描述 `auth` 模块中两类接口及其实现的职责边界，旨在为维护者提供清晰的分层约定，避免将业务逻辑混入数据访问层。

主要对象

- 存储接口（`Repo`）：负责持久化相关的 CRUD 和查询操作，保持为薄的存储抽象。
  - 位置示例： [internal/auth/biz/repo.go](internal/auth/biz/repo.go#L1)
  - 典型方法：`GetUserByID`, `SearchActiveUsers`, `GetIdentityByProviderAndSub`, `CreateUserAndIdentity`, `UpdateIdentityLastLogin`, `GetPermissionsByUserID`。
  - 责任：只返回权威的、未经缓存或业务加工的原始数据。任何缓存、合并、权限评估或策略决策都不应由此层承担。

- 权限检查接口（`PermissionCheckRepo`）：提供高层的权限查询/判断能力，可能包含缓存与策略逻辑。
  - 位置示例： [internal/auth/biz/permission_repo.go](internal/auth/biz/permission_repo.go#L1)
  - 典型方法：`ListUserPermissions`, `HasPermission`。
  - 责任：对上游（调用方）提供便捷的权限能力；内部可通过 `Repo.GetPermissionsByUserID` 获取原始数据并执行缓存或评估。

PermissionService（实现示例）

- 实现位置： [internal/auth/service/permission_service.go](internal/auth/service/permission_service.go#L1)
- 职责：使用 `authBiz.Repo` 获取原始权限列表，并在此基础上提供：
  - 可选的内存 TTL 缓存（通过构造参数 `ttl` 启用/禁用）；
  - 便利方法 `HasPermission`；
  - 缓存失效辅助方法 `InvalidateUser`（可选）。
- 设计动机：把缓存和业务决策放在 service 层，有助于保持 `Repo` 的单一职责，使数据层实现更简单、易于替换或测试。

依赖注入与使用示例

- 在需要权限能力的上层（如 workflow 服务）注入 `authBiz.PermissionCheckRepo`：

  - 构造：`permissionChecker := authService.NewPermissionService(repoImpl, ttl)`
  - 注入：把 `permissionChecker` 传给需要权限校验的服务（例如 task/instance/process services）。

为什么不把权限方法合并回 `Repo`？（风险与权衡）

- 合并后会使 `Repo` 同时承担持久化和业务缓存/评估职责，导致：
  - 实现复杂度上升，数据层实现者需知道业务策略或缓存需求；
  - 测试与替换成本增加（难以使用纯数据存根替代实现）；
  - 违反单一职责原则，不利于长期维护。

如果确实要合并（不推荐）——需要的修改步骤

1. 在 `internal/auth/biz/repo.go` 将 `HasPermission` 与 `ListUserPermissions` 加入 `Repo`。
2. 修改所有 `PermissionCheckRepo` 的注入点，改为接收 `authBiz.Repo`（并更新构造函数）。
3. 在 `internal/auth/data` 的具体 Repo 实现中实现权限方法；决定是否在数据层加入缓存（通常不建议）。
4. 移除或重构 `PermissionService`，确保所有使用点的行为一致。

推荐

- 保持当前分离：`Repo`（存储） vs `PermissionCheckRepo`（业务/缓存）。
- 在需要时，通过 `PermissionService` 增添缓存或策略，而不是修改数据层实现。

维护者注：

