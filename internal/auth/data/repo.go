package data

import (
	"context"
	"fmt"
	"time"

	authBiz "github.com/hobbyGG/Dawnix/internal/auth/biz"
	authModel "github.com/hobbyGG/Dawnix/internal/auth/data/model"
	coreData "github.com/hobbyGG/Dawnix/internal/workflow/data"

	//model "github.com/hobbyGG/Dawnix/internal/auth/data/model"
	"gorm.io/gorm"
)

type Repo struct {
	db *coreData.Data
}

func NewRepo(db *coreData.Data) authBiz.Repo {
	return &Repo{db: db}
}

func (r *Repo) GetUserByID(ctx context.Context, userID string) (*authBiz.User, error) {
	var user authModel.User
	if err := r.db.DB(ctx).WithContext(ctx).First(&user, "user_id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}
	return userToDomain(&user), nil
}

func (r *Repo) SearchActiveUsers(ctx context.Context, keyword string, limit int) ([]*authBiz.User, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := r.db.DB(ctx).WithContext(ctx).
		Model(&authModel.User{}).
		Where("status = ?", authBiz.UserStatusActive)
	if keyword != "" {
		likeValue := "%" + keyword + "%"
		query = query.Where("display_name ILIKE ? OR user_id ILIKE ?", likeValue, likeValue)
	}

	var users []authModel.User
	if err := query.Order("display_name ASC, user_id ASC").Limit(limit).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("search active users failed: %w", err)
	}

	result := make([]*authBiz.User, 0, len(users))
	for i := range users {
		result = append(result, userToDomain(&users[i]))
	}
	return result, nil
}

func (r *Repo) GetIdentityByProviderAndSub(ctx context.Context, provider string, providerSub string) (*authBiz.AuthIdentity, error) {
	var identity authModel.AuthIdentity
	err := r.db.DB(ctx).WithContext(ctx).
		Where("provider = ? AND provider_sub = ?", provider, providerSub).
		First(&identity).Error
	if err != nil {
		return nil, fmt.Errorf("get identity by provider and subject failed: %w", err)
	}
	return identityToDomain(&identity), nil
}

func (r *Repo) CreateUserAndIdentity(ctx context.Context, user *authBiz.User, identity *authBiz.AuthIdentity) error {
	if user == nil {
		return fmt.Errorf("user is nil")
	}
	if identity == nil {
		return fmt.Errorf("identity is nil")
	}

	userPO := userToPO(user)
	identityPO := identityToPO(identity)

	if err := r.db.DB(ctx).WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(userPO).Error; err != nil {
			return fmt.Errorf("create user failed: %w", err)
		}
		if err := tx.Create(identityPO).Error; err != nil {
			return fmt.Errorf("create identity failed: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("create user and identity failed: %w", err)
	}
	return nil
}

func userToDomain(user *authModel.User) *authBiz.User {
	if user == nil {
		return nil
	}
	return &authBiz.User{
		UserID:      user.UserID,
		DisplayName: user.DisplayName,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

func identityToDomain(identity *authModel.AuthIdentity) *authBiz.AuthIdentity {
	if identity == nil {
		return nil
	}
	return &authBiz.AuthIdentity{
		ID:             identity.ID,
		UserID:         identity.UserID,
		Provider:       identity.Provider,
		ProviderSub:    identity.ProviderSub,
		CredentialHash: identity.CredentialHash,
		LastLoginAt:    identity.LastLoginAt,
	}
}

func userToPO(user *authBiz.User) *authModel.User {
	if user == nil {
		return nil
	}
	return &authModel.User{
		UserID:      user.UserID,
		DisplayName: user.DisplayName,
		Status:      user.Status,
	}
}

func identityToPO(identity *authBiz.AuthIdentity) *authModel.AuthIdentity {
	if identity == nil {
		return nil
	}
	return &authModel.AuthIdentity{
		UserID:         identity.UserID,
		Provider:       identity.Provider,
		ProviderSub:    identity.ProviderSub,
		CredentialHash: identity.CredentialHash,
	}
}

func (r *Repo) UpdateIdentityLastLogin(ctx context.Context, id int64, loginAtUnix int64) error {
	loginAt := time.Unix(loginAtUnix, 0)
	result := r.db.DB(ctx).WithContext(ctx).Model(&authModel.AuthIdentity{}).Where("id = ?", id).Update("last_login_at", loginAt)
	if result.Error != nil {
		return fmt.Errorf("update identity last login failed: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 新增权限管理有关方法，按用户查询权限
func (r *Repo) GetPermissionsByUserID(ctx context.Context, userID string) ([]string, error) {
	//用户ID -> 用户绑定了哪些角色 -> 查角色拥有哪些权限 -> 返回权限列表 
	//你能看到什么菜单、能调用什么接口，全靠这段代码查出来。
	var perms []string  //perms为字符串切片
	//表名采用model.TableName()进行动态查询
	db := r.db.DB(ctx).WithContext(ctx) //从coreData.Data中拿到gorm.DB 并设置ctx
	permTable := authModel.Permission{}.TableName() //权限表(存放接口码)
	rpTable := authModel.RolePermission{}.TableName() //角色权限关联表
	roleTable := authModel.Role{}.TableName() //角色表
	urTable := authModel.UserRole{}.TableName()  //用户-角色关联表
    //权限管理核心结构: 用户->用户角色表->角色->角色权限表->权限
	err := db.Table(permTable). //告诉gorm从哪张表开始查
		Select(permTable+".permission_code"). //选择查询字段 只查权限码，不查多余数据
		Joins("JOIN "+rpTable+" rp ON rp.permission_id = "+permTable+".id"). //两张表连起来，外键关联 
		Joins("JOIN "+roleTable+" ar ON ar.id = rp.role_id").
		Joins("JOIN "+urTable+" ur ON ur.role_id = ar.id").
		Where("ur.user_id = ? AND "+permTable+".status = 'ACTIVE' AND ar.deleted_at IS NULL", userID).//条件过滤只查当前用户，只查求启用的权限
		Pluck(permTable+".permission_code", &perms).Error //快速取出一列数据 直接把所有权限码丢进 []string
    if err != nil {
		return nil ,err //所有的数据库操作都必须判断错误
	}
	return perms, err
}
// 1.传入 user_id
// 2.找到用户拥有哪些角色（auth_user_role）
// 3.找到这些角色拥有哪些权限（auth_role_permission）
// 4.找到权限码（auth_permission）
// 5.返回 permission_code 列表