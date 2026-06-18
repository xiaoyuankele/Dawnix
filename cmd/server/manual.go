package main

import (
	"context"
	"fmt"
	"time"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hobbyGG/Dawnix/api"
	authAPI "github.com/hobbyGG/Dawnix/api/auth"
	"github.com/hobbyGG/Dawnix/api/workflow"
	"github.com/hobbyGG/Dawnix/internal/auth/authorization"
	authData "github.com/hobbyGG/Dawnix/internal/auth/data"
	authModel "github.com/hobbyGG/Dawnix/internal/auth/data/model"
	authService "github.com/hobbyGG/Dawnix/internal/auth/service"
	"github.com/hobbyGG/Dawnix/internal/workflow/biz"
	"github.com/hobbyGG/Dawnix/internal/workflow/conf"
	"github.com/hobbyGG/Dawnix/internal/workflow/data"
	dataModel "github.com/hobbyGG/Dawnix/internal/workflow/data/model"
	"github.com/hobbyGG/Dawnix/internal/workflow/service"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type App struct {
	Server   *gin.Engine
	HTTPAddr string
	Cleanup  func()
}

func (a *App) Run() error {
	if a.HTTPAddr == "" {
		a.HTTPAddr = ":8080"
	}
	return a.Server.Run(a.HTTPAddr)
}

func NewAppManual(logger *zap.Logger, cfg *conf.Bootstrap) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}
	// 数据库初始化化
	db, err := gorm.Open(postgres.Open(cfg.Data.Database.DSN), &gorm.Config{
		NamingStrategy:                           schema.NamingStrategy{SingularTable: true, TablePrefix: "dawnix_"},
		PrepareStmt:                              true,
		SkipDefaultTransaction:                   true,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("fail to initialize postgresSQL: %w", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(cfg.Data.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Data.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Data.Database.ConnMaxLifetime) * time.Minute)
	db.AutoMigrate(
		&dataModel.ProcessDefinition{},
		&dataModel.ProcessTask{},
		&dataModel.ProcessInstance{},
		&dataModel.Execution{},
		//&dataModel.ProcessInstanceHistory{},//新添加的ProcessInstanceHistory模型 2026.4.23
		&dataModel.Record{},
		&authModel.User{},
		&authModel.AuthIdentity{},
		//新加权限管理四张表格
		&authModel.Role{},
		&authModel.Permission{},
		&authModel.UserRole{},
		&authModel.RolePermission{},
	)

	// rdb 初始化
	redOpts := &redis.Options{
		Addr: cfg.Data.Redis.Addr,
	}
	rdb := redis.NewClient(redOpts)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("fail to initialize redis: %w", err)
	}

	dataObj, cleanup, err := data.NewData(db)
	if err != nil {
		return nil, fmt.Errorf("fail to initialize data layer: %w", err)
	}

	// data注入repo
	processDefinitionRepo := data.NewProcessDefinitionRepo(dataObj)
	instanceRepo := data.NewInstanceRepo(dataObj)
	executionRepo := data.NewExecutionRepo(dataObj)
	taskRepo := data.NewTaskRepo(dataObj)
	RecordRepo := data.NewRecordRepo(dataObj)

	// MQ 初始化（基础设施实现位于 data 层）
	mq := data.NewRedisMQ(rdb)
	nodeRegistry := biz.NewDefaultNodeRegistry(biz.NodeDeps{
		TaskRepo:      taskRepo,
		InstanceRepo:  instanceRepo,
		ExecutionRepo: executionRepo,
		ServiceTaskMQ: data.NewServiceTaskMQ(mq),
	}, biz.NodeFeatures{
		EmailServiceEnabled: cfg.Biz.Features.EmailService.Enabled,
	})

	// scheduler初始化
	txManager := data.NewTransactionManager(db)
	scheduler := biz.NewScheduler(
		txManager,
		processDefinitionRepo,
		instanceRepo,
		executionRepo,
		taskRepo,
		nodeRegistry,
		RecordRepo,
	)

	authRepo := authData.NewRepo(dataObj)

	// 初始化 Casbin（使用与 casbin/v3 匹配的 gorm-adapter/v3）
	// 这样 Casbin 的策略能够落到独立的 casbin_rule 表中，满足生产环境持久化要求。
	adapter, err := gormadapter.NewAdapterByDBUseTableName(db, "", "casbin_rule")
	if err != nil {
		return nil, fmt.Errorf("fail to initialize casbin adapter: %w", err)
	}
	enforcer, err := casbin.NewEnforcer("internal/auth/casbin_model.conf", adapter)
	if err != nil {
		return nil, fmt.Errorf("fail to create casbin enforcer: %w", err)
	}
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("fail to load casbin policy: %w", err)
	}

	// 从数据库同步 role -> permission
	type rpRow struct {
		RoleName string
		PermCode string
	}
	var rps []rpRow
	rpTable := authModel.RolePermission{}.TableName()
	permTable := authModel.Permission{}.TableName()
	roleTable := authModel.Role{}.TableName()
	if err := db.Table(rpTable + " rp").Select("ar.role_name as role_name, p.permission_code as perm_code").Joins("join " + permTable + " p on p.id = rp.permission_id").Joins("join " + roleTable + " ar on ar.id = rp.role_id").Where("p.status = 'ACTIVE'").Scan(&rps).Error; err != nil {
		return nil, fmt.Errorf("load role-permission failed: %w", err)
	}
	for _, row := range rps {
		_, _ = enforcer.AddPolicy(row.RoleName, row.PermCode, "*")
	}

	// 同步 user -> role
	type urRow struct {
		UserID   string
		RoleName string
	}
	var urs []urRow
	urTable := authModel.UserRole{}.TableName()
	if err := db.Table(urTable + " ur").Select("ur.user_id, ar.role_name as role_name").Joins("join " + roleTable + " ar on ar.id = ur.role_id").Where("ar.deleted_at IS NULL").Scan(&urs).Error; err != nil {
		return nil, fmt.Errorf("load user-role failed: %w", err)
	}
	for _, row := range urs {
		_, _ = enforcer.AddGroupingPolicy(row.UserID, row.RoleName)
	}
	if err := enforcer.SavePolicy(); err != nil {
		return nil, fmt.Errorf("save casbin policy failed: %w", err)
	}
	// Casbin 策略已持久化到 casbin_rule 表，服务重启后仍可加载。

	processDefinitionSvc := service.NewProcessDefinitionService(processDefinitionRepo, logger, cfg.Biz.Features.EmailService.Enabled)
	processDefinitionHandler := workflow.NewProcessDefinitionHandler(processDefinitionSvc, logger)

	instanceSvc := service.NewInstanceService(instanceRepo, scheduler, logger)
	instanceHandler := workflow.NewInstanceHandler(instanceSvc, logger)

	//新加Record接口
	recordSvc := service.NewRecordService(RecordRepo, logger)
	recordHandler := workflow.NewRecordHandler(recordSvc, logger)

	taskSvc := service.NewTaskService(taskRepo, scheduler, logger, cfg.Biz.Task.DefaultScope)
	taskHandler := workflow.NewTaskHandler(taskSvc, logger)

	authSvc, err := authService.NewService(authRepo, authService.Config{
		JWTSecret:        cfg.Auth.JWT.Secret,
		JWTIssuer:        cfg.Auth.JWT.Issuer,
		JWTExpireMinutes: cfg.Auth.JWT.ExpireMinutes,
	}, logger)
	if err != nil {
		return nil, fmt.Errorf("fail to initialize auth service: %w", err)
	}
	authHandler := authAPI.NewHandler(authSvc, logger)
	enumHandler := workflow.NewEnumHandler(cfg.Biz.Features.EmailService.Enabled, authSvc)
	// JWT 中间件：验证请求中的 token，提取用户 ID 到 context
	authMiddleware := authService.JWTMiddleware(authSvc)

	// Casbin 授权中间件：基于用户 ID 和请求路由进行权限检查
	// 重要：必须在 JWT 中间件之后注册，因为它依赖 JWT 中间件注入的 uid
	casbinMiddleware := authorization.Middleware(enforcer)

	// 允许跨域中间件配置
	config := cors.DefaultConfig()
	config.AllowOrigins = cfg.Server.CORS.AllowOrigins
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}

	// ========== 步骤 3: 注册所有路由的权限要求 ==========
	// 在路由构建前，一次性注册所有受保护端点需要的权限
	// 这些映射会被 Casbin 中间件使用，在请求进入 handler 前进行检查
	authorization.RegisterAllRoutePermissions()

	r := api.NewRouter(
		[]gin.HandlerFunc{cors.New(config), authMiddleware, casbinMiddleware},
		authHandler,
		processDefinitionHandler,
		enumHandler,
		instanceHandler,
		taskHandler,
		recordHandler,
	)

	return &App{
		Server:   r,
		HTTPAddr: cfg.Server.HTTP.Addr,
		Cleanup: func() {
			cleanup()
			_ = rdb.Close()
		},
	}, nil
}
