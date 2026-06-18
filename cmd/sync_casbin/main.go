package main

import (
	"fmt"
	"os"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	authModel "github.com/hobbyGG/Dawnix/internal/auth/data/model"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		fmt.Println("DATABASE_DSN is required")
		os.Exit(2)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("open db failed: %v\n", err)
		os.Exit(2)
	}

	adapter, err := gormadapter.NewAdapterByDBUseTableName(db, "", "casbin_rule")
	if err != nil {
		fmt.Printf("create adapter failed: %v\n", err)
		os.Exit(2)
	}

	enforcer, err := casbin.NewEnforcer("internal/auth/casbin_model.conf", adapter)
	if err != nil {
		fmt.Printf("create enforcer failed: %v\n", err)
		os.Exit(2)
	}
	if err := enforcer.LoadPolicy(); err != nil {
		fmt.Printf("load policy failed: %v\n", err)
		os.Exit(2)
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
		fmt.Printf("load role-permission failed: %v\n", err)
		os.Exit(2)
	}
	for _, row := range rps {
		_, _ = enforcer.AddPolicy(row.RoleName, row.PermCode, "*")
	}

	// 从数据库同步 user -> role
	type urRow struct {
		UserID   string
		RoleName string
	}
	var urs []urRow
	urTable := authModel.UserRole{}.TableName()
	if err := db.Table(urTable + " ur").Select("ur.user_id, ar.role_name as role_name").Joins("join " + roleTable + " ar on ar.id = ur.role_id").Where("ar.deleted_at IS NULL").Scan(&urs).Error; err != nil {
		fmt.Printf("load user-role failed: %v\n", err)
		os.Exit(2)
	}
	for _, row := range urs {
		_, _ = enforcer.AddGroupingPolicy(row.UserID, row.RoleName)
	}
	if err := enforcer.SavePolicy(); err != nil {
		fmt.Printf("save policy failed: %v\n", err)
		os.Exit(2)
	}

	// 输出结果，便于人工确认
	fmt.Printf("casbin policy sync complete: %d role-permission, %d user-role\n", len(rps), len(urs))
}
