package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"

	"github.com/hobbyGG/Dawnix/internal/workflow/biz"
	"github.com/hobbyGG/Dawnix/internal/workflow/domain"
	"go.uber.org/zap"
)

// ProcessDefinitionService 处理流程定义的业务逻辑
//
// 权限管理优化：
//   - 移除了原有的 permissionChecker 字段和构造参数
//   - 不再在 Create/List/Detail/Update/Delete 方法中调用 requirePermission()
//   - 权限检查由 Casbin 中间件在请求入口完成
//   - 此 service 接收到的请求已确保用户已认证且已授权
type ProcessDefinitionService struct {
    repo                biz.ProcessDefinitionRepo
    logger              *zap.Logger
    emailServiceEnabled bool
}

// NewProcessDefinitionService 创建流程定义服务
func NewProcessDefinitionService(repo biz.ProcessDefinitionRepo, logger *zap.Logger, emailServiceEnabled bool) *ProcessDefinitionService {
	return &ProcessDefinitionService{
		repo:                repo,
		logger:              logger,
		emailServiceEnabled: emailServiceEnabled,
	}
}

// CreateProcessDefinition 创建一个新的流程定义
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.definition.create" 权限
func (s *ProcessDefinitionService) CreateProcessDefinition(c context.Context, userID string, params *biz.ProcessDefinitionCreateParams) (int64, error) {
	model, err := s.validateAndBuildModel(params)
	if err != nil {
		return 0, err
	}
	model.CreatedBy = userID
	model.UpdatedBy = userID
	id, err := s.repo.Create(c, model)
	if err != nil {
		return 0, fmt.Errorf("create failed: %w", err)
	}
	return id, nil
}

// ListProcessDefinitions 列出流程定义列表
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.definition.list" 权限
func (s *ProcessDefinitionService) ListProcessDefinitions(ctx context.Context, userID string, params *biz.ProcessDefinitionListParams) ([]domain.ProcessDefinition, error) {
	// 这里实现获取流程模板列表的业务逻辑
	// 业务校验：分页参数是否合法
	pdList, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("fail to get processDefinition list: %w", err)
	}
	return pdList, nil
}

// GetProcessDefinitionDetail 获取流程定义详情
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.definition.detail" 权限
func (s *ProcessDefinitionService) GetProcessDefinitionDetail(ctx context.Context, userID string, id int64) (*domain.ProcessDefinition, error) {
	// 这里实现获取流程模板详情的业务逻辑
	pdDetail, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fail to get processDefinition detail: %w", err)
	}
	return pdDetail, nil
}

// DeleteProcessDefinition 删除一个流程定义
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.definition.delete" 权限
func (s *ProcessDefinitionService) DeleteProcessDefinition(ctx context.Context, userID string, id int64) error {
	// 这里实现删除流程模板的业务逻辑
	// 业务校验：流程模板是否存在，是否允许删除等

	s.repo.DeleteByID(ctx, id)
	return nil
}

// UpdateProcessDefinition 更新一个流程定义
//
// 权限注意：此方法调用前，Casbin 中间件已验证用户拥有 "workflow.definition.update" 权限
func (s *ProcessDefinitionService) UpdateProcessDefinition(ctx context.Context, userID string, id int64, params *biz.ProcessDefinitionCreateParams) error {
	if id <= 0 {
		return fmt.Errorf("id is invalid")
	}
	existModel, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get processDefinition by id failed: %w", err)
	}

	model, err := s.validateAndBuildModel(params)
	if err != nil {
		return err
	}

	model.ID = existModel.ID
	model.Version = existModel.Version
	model.IsActive = existModel.IsActive
	model.CreatedAt = existModel.CreatedAt
	model.CreatedBy = existModel.CreatedBy
	model.UpdatedBy = userID
	if model.Code == "" {
		model.Code = existModel.Code
	}

	err = s.repo.Update(ctx, model)
	if err != nil {
		return fmt.Errorf("fail to update processDefinition: %w", err)
	}
	return nil
}

func (s *ProcessDefinitionService) validateAndBuildModel(params *biz.ProcessDefinitionCreateParams) (*domain.ProcessDefinition, error) {
	if params == nil {
		return nil, fmt.Errorf("params is nil")
	}
	if params.Structure == nil {
		return nil, fmt.Errorf("structure is nil")
	}

	// 表单信息检查，暂时跳过
	// if err := validateFormDefinition(params.FormDefinition); err != nil {
	// 	return nil, fmt.Errorf("invalid form_definition: %w", err)
	// }
	if err := validateGraphStructure(params.Structure); err != nil {
		return nil, fmt.Errorf("invalid structure graph: %w", err)
	}
	if err := validateUserTaskApprovers(params.Structure); err != nil {
		return nil, fmt.Errorf("invalid structure approvers: %w", err)
	}
	if err := validateXORRoutingRules(params.Structure); err != nil {
		return nil, fmt.Errorf("invalid structure routing rules: %w", err)
	}
	if err := validateInclusiveRoutingRules(params.Structure); err != nil {
		return nil, fmt.Errorf("invalid structure routing rules: %w", err)
	}

	for _, node := range params.Structure.Nodes {
		if node.Type == domain.NodeTypeEmailService {
			if !s.emailServiceEnabled {
				return nil, fmt.Errorf("email service node is disabled")
			}
			var emailParams domain.EmailNodeParams
			if err := json.Unmarshal(node.Properties, &emailParams); err != nil {
				return nil, fmt.Errorf("fail to unmarshal email service properties: %w", err)
			}
			if err := validateEmailNodeParams(emailParams); err != nil {
				return nil, fmt.Errorf("invalid email service properties: %w", err)
			}
		}
	}

	model, err := paramsToProcessDef(params)
	if err != nil {
		return nil, fmt.Errorf("convert request to model failed: %w", err)
	}
	return model, nil
}

// func validateFormDefinition(items []biz.FormDataItem) error {
// 	if err := biz.ValidateFormDataItems(items, biz.FormValidationModeDefinition); err != nil {
// 		return err
// 	}
// 	return nil
// }

func validateEmailNodeParams(params domain.EmailNodeParams) error {
	if params.To == "" {
		return fmt.Errorf("to is required")
	}
	if _, err := mail.ParseAddress(params.To); err != nil {
		return fmt.Errorf("invalid to address: %w", err)
	}
	if params.Subject == "" {
		return fmt.Errorf("subject is required")
	}
	if params.Body == "" {
		return fmt.Errorf("body is required")
	}
	return nil
}

func validateGraphStructure(graph *domain.GraphModel) error {
	if graph == nil {
		return fmt.Errorf("graph is nil")
	}
	if len(graph.Nodes) == 0 {
		return fmt.Errorf("graph must contain at least one node")
	}

	// 校验node的基本信息
	nodeByID := make(map[string]domain.NodeModel, len(graph.Nodes))
	startCount := 0
	endCount := 0
	for i, node := range graph.Nodes {
		// 每个节点的基本信息校验
		if node.ID == "" {
			return fmt.Errorf("node[%d].id is required", i)
		}
		if node.Type == "" {
			return fmt.Errorf("node[%d].type is required", i)
		}
		if _, exists := nodeByID[node.ID]; exists {
			return fmt.Errorf("duplicate node id: %s", node.ID)
		}
		nodeByID[node.ID] = node

		// 必须要有一个开始与结束
		switch node.Type {
		case domain.NodeTypeStart:
			startCount++
		case domain.NodeTypeEnd:
			endCount++
		}
	}
	if startCount != 1 {
		return fmt.Errorf("graph must contain exactly one start node, got %d", startCount)
	}
	if endCount == 0 {
		return fmt.Errorf("graph must contain at least one end node")
	}

	//
	inDegree := make(map[string]int, len(nodeByID))
	outDegree := make(map[string]int, len(nodeByID))
	edgeIDs := make(map[string]struct{}, len(graph.Edges))
	for i, edge := range graph.Edges {
		if edge.ID == "" {
			return fmt.Errorf("edge[%d].id is required", i)
		}
		if _, exists := edgeIDs[edge.ID]; exists {
			// 重复的边 id 校验
			return fmt.Errorf("duplicate edge id: %s", edge.ID)
		}
		edgeIDs[edge.ID] = struct{}{}

		// 空边/连接不存在节点的边
		if edge.SourceNode == "" || edge.TargetNode == "" {
			return fmt.Errorf("edge %s source and target are required", edge.ID)
		}
		if _, exists := nodeByID[edge.SourceNode]; !exists {
			return fmt.Errorf("edge %s source node not found: %s", edge.ID, edge.SourceNode)
		}
		if _, exists := nodeByID[edge.TargetNode]; !exists {
			return fmt.Errorf("edge %s target node not found: %s", edge.ID, edge.TargetNode)
		}

		outDegree[edge.SourceNode]++
		inDegree[edge.TargetNode]++
	}

	for _, node := range graph.Nodes {
		// 开始节点不能有入边
		if node.Type == domain.NodeTypeStart && inDegree[node.ID] > 0 {
			return fmt.Errorf("start node %s cannot have incoming edges", node.ID)
		}

		// 非终点不能没有出边
		if node.Type != domain.NodeTypeEnd && outDegree[node.ID] == 0 {
			return fmt.Errorf("node %s has no outgoing edges", node.ID)
		}

		// 终点不能有出边
		if node.Type == domain.NodeTypeEnd && outDegree[node.ID] > 0 {
			return fmt.Errorf("end node %s cannot have outgoing edges", node.ID)
		}

		// 非网关节点不能有多个出边
		if !domain.IsGateway(node.Type) && outDegree[node.ID] > 1 {
			return fmt.Errorf("only gateway can have more then 1 edge")
		}
	}

	return nil
}

func validateUserTaskApprovers(graph *domain.GraphModel) error {
	if graph == nil {
		return fmt.Errorf("graph is nil")
	}

	for _, node := range graph.Nodes {
		if node.Type != domain.NodeTypeUserTask {
			continue
		}
		if len(node.Candidates.Users) == 0 {
			return fmt.Errorf("user task node %s must specify at least one approver", node.ID)
		}
		for idx, userID := range node.Candidates.Users {
			if userID == "" {
				return fmt.Errorf("user task node %s approver[%d] is empty", node.ID, idx)
			}
		}
	}

	return nil
}

func validateXORRoutingRules(graph *domain.GraphModel) error {
	if graph == nil {
		return fmt.Errorf("graph is nil")
	}

	edgesBySource := graph.EdgesBySource()

	for _, node := range graph.Nodes {
		if node.Type != domain.NodeTypeXORGateway {
			continue
		}

		edges := edgesBySource[node.ID]
		if len(edges) == 0 {
			return fmt.Errorf("xor node %s has no outgoing edges", node.ID)
		}

		defaultCount := 0
		for _, edge := range edges {
			condition := edge.Condition
			if edge.IsDefault {
				defaultCount++
				if condition != "" {
					return fmt.Errorf("xor node %s edge %s: default edge cannot define condition", node.ID, edge.ID)
				}
				continue
			}

			if condition == "" {
				return fmt.Errorf("xor node %s edge %s: condition is required", node.ID, edge.ID)
			}
		}

		if defaultCount > 1 {
			return fmt.Errorf("xor node %s has %d default edges, only one is allowed", node.ID, defaultCount)
		}
	}

	return nil
}

func validateInclusiveRoutingRules(graph *domain.GraphModel) error {
	if graph == nil {
		return fmt.Errorf("graph is nil")
	}

	edgesBySource := graph.EdgesBySource()

	for _, node := range graph.Nodes {
		if node.Type != domain.NodeTypeInclusiveGateway {
			continue
		}

		edges := edgesBySource[node.ID]
		if len(edges) == 0 {
			return fmt.Errorf("inclusive node %s has no outgoing edges", node.ID)
		}

		defaultCount := 0
		for _, edge := range edges {
			if edge.IsDefault {
				defaultCount++
				if edge.Condition != "" {
					return fmt.Errorf("inclusive node %s edge %s: default edge cannot define condition", node.ID, edge.ID)
				}
			}
		}

		if defaultCount > 1 {
			return fmt.Errorf("inclusive node %s has %d default edges, only one is allowed", node.ID, defaultCount)
		}
	}

	return nil
}
