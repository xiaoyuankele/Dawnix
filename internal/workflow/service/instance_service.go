package service

import (
	"context"
	"fmt"

	"github.com/hobbyGG/Dawnix/internal/workflow/biz"
	"github.com/hobbyGG/Dawnix/internal/workflow/domain"
	"go.uber.org/zap"
	//auth "github.com/hobbyGG/Dawnix/internal/auth"
)

type InstanceService struct {
	instanceRepo      biz.InstanceRepo
	scheduler         biz.InstanceScheduler
	logger            *zap.Logger
	//authrepo        auth.Repo
}

func NewInstanceService(instanceRepo biz.InstanceRepo, scheduler biz.InstanceScheduler, logger *zap.Logger) *InstanceService { //,authrepo auth.Repo
	return &InstanceService{instanceRepo: instanceRepo, scheduler: scheduler, logger: logger} //, authrepo: authrepo
}

// CreateInstance 创建一个新的流程实例
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.instance.create" 权限
func (s *InstanceService) CreateInstance(ctx context.Context, params *biz.StartProcessInstanceParams) (int64, error) {
    if params == nil {
        return 0, fmt.Errorf("create instance params is nil")
    }
    if params.SubmitterID == "" {
        return 0, fmt.Errorf("submitter id is required")
    }

	// 启动一个流程实例
	id, err := s.scheduler.StartProcessInstance(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("scheduler start process instance failed: %w", err)
	}
	return id, nil
}

// ListInstances 列出流程实例列表
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.instance.list" 权限
func (s *InstanceService) ListInstances(ctx context.Context, userID string, params *biz.ListInstancesParams) ([]domain.ProcessInstance, error) {
	instances, err := s.instanceRepo.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list instances failed: %w", err)
	}
	return instances, nil
}

// GetInstanceDetail 获取流程实例详情
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.instance.detail" 权限
func (s *InstanceService) GetInstanceDetail(ctx context.Context, userID string, id int64) (*InstanceDetail, error) {

	instance, executions, err := s.instanceRepo.GetWithExecutionsByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get instance by id failed: %w", err)
	}

	// 拼装返回信息
	detail := &InstanceDetail{
		Inst:       instance,
		Executions: executions,
	}

	return detail, nil
}

// DeleteInstance 删除一个流程实例
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.instance.delete" 权限
func (s *InstanceService) DeleteInstance(ctx context.Context, userID string, id int64) error {
	if err := s.instanceRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete instance failed: %w", err)
	}
	return nil
}
