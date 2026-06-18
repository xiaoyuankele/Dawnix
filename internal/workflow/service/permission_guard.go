package service

import (
	"context"
	"fmt"

	authBiz "github.com/hobbyGG/Dawnix/internal/auth/biz"
)

const (
	permDefinitionCreate = "workflow.definition.create"
	permDefinitionList   = "workflow.definition.list"
	permDefinitionDetail = "workflow.definition.detail"
	permDefinitionUpdate = "workflow.definition.update"
	permDefinitionDelete = "workflow.definition.delete"

	permInstanceCreate = "workflow.instance.create"
	permInstanceList   = "workflow.instance.list"
	permInstanceDetail = "workflow.instance.detail"
	permInstanceDelete = "workflow.instance.delete"

	permTaskDetail   = "workflow.task.detail"
	permTaskList     = "workflow.task.list"
	permTaskComplete = "workflow.task.complete"
)

// Deprecated: requirePermission used to perform in-service permission checks.
// Authorization has been moved to Casbin middleware which runs before
// requests enter business logic. Keep this function only for compatibility
// with any legacy internal callers that may still invoke it.
func requirePermission(ctx context.Context, checker authBiz.PermissionCheckRepo, userID, permission string) error {
	if checker == nil {
		return fmt.Errorf("permission checker is nil")
	}
	if userID == "" {
		return fmt.Errorf("user id is required")
	}
	ok, err := checker.HasPermission(ctx, userID, permission)
	if err != nil {
		return fmt.Errorf("check permission failed: %w", err)
	}
	if !ok {
		return fmt.Errorf("permission denied: %s", permission)
	}
	return nil
}
