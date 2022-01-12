package my_casbin

import (
	"backend_scratch/config"
	"backend_scratch/internal/db"
	"backend_scratch/pkg/logging"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/util"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
)

var enforcer *casbin.Enforcer

func init() {
	appConfig := config.GetAppConfig()

	adapter, err := gormadapter.NewAdapterByDBUseTableName(db.GetDbHandler(),
		"", "sys_casbin")
	if err != nil {
		logging.Fatal("failed to init casbin adapter", zap.Error(err))
		panic(err)
	}

	m, err := model.NewModelFromFile(appConfig.Auth.ModelPath)
	if err != nil {
		logging.Fatal("failed to read casbin model", zap.Error(err))
		panic(err)
	}

	enforcer, err = casbin.NewEnforcer(m, adapter)
	if err != nil {
		logging.Fatal("failed to enforce casbin", zap.Error(err))
		panic(err)
	}
	if appConfig.AppDebug {
		enforcer.EnableLog(true)
	}
	// 匹配/user/:id的路
	enforcer.AddNamedDomainMatchingFunc("g", "KeyMatch2", util.KeyMatch2)
	enforcer.BuildRoleLinks()
	if err = enforcer.LoadPolicy(); err != nil {
		logging.Fatal("failed to load policy", zap.Error(err))
		panic(err)
	}
	initDefaultPermission()
	enforcer.LoadPolicy()
}

func initDefaultPermission() {
	items := [][]string{
		{"user", "/api/v1/users", "GET"},
		{"user", "/api/v1/users/:id", "GET"},
		{"user", "/api/v1/roles", "GET"},
		{"user", "/api/v1/roles/:id", "GET"},
		{"user", "/api/v1/users/reset_pwd", "PUT"},
	}
	if _, err := enforcer.AddPolicies(items); err != nil {
		logging.Fatal("failed to check default role permission", zap.Error(err))
	}
}

func AddRolePermission(role, uri, method string) error {
	_, err := enforcer.AddPolicy(role, uri, method)
	if err != nil {
		logging.Errorf("failed to add role permission", err)
		return err
	}
	return nil
}

func AddRolePermissions(rules [][]string) error {
	_, err := enforcer.AddPolicies(rules)
	if err != nil {
		logging.Errorf("failed to add role permissions", err)
		return err
	}
	return nil
}

func GetEnforcer() *casbin.Enforcer {
	return enforcer
}
