package my_casbin

import (
	"backend_scratch/config"
	"backend_scratch/internal/db"
	"backend_scratch/pkg/logging"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/util"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/pkg/errors"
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
	enforcer.LoadPolicy()
}

func ReloadPolicy() error {
	if enforcer == nil {
		logging.Fatal("casbin enforer is not loaded")
		panic(errors.New("no enforcer"))
	}
	return enforcer.LoadPolicy()
}

func GetEnforcer() *casbin.Enforcer {
	return enforcer
}
