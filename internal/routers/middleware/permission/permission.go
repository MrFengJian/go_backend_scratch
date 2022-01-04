package permission

import (
	"backend_scratch/config"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/pkg/logging"
	"github.com/casbin/casbin"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
)

var enforcer *casbin.Enforcer

func init() {
	appConfig := config.GetAppConfig()

	adapter, err := gormadapter.NewAdapterByDB(db.GetDbHandler())
	if err != nil {
		logging.Fatal("failed to init casbin adapter", zap.Error(err))
		panic(err)
	}

	enforcer = casbin.NewEnforcer(appConfig.Auth.ModelPath, adapter)
	if appConfig.AppDebug {
		enforcer.EnableLog(true)
	}
	if err = enforcer.LoadPolicy(); err != nil {
		logging.Fatal("failed to load policy", zap.Error(err))
		panic(err)
	}
}

func CheckPermission() core.HandlerFunc {
	return func(c core.Context) {

		// 在auth后面，进行权限校验
		//val, exists := context.Get(constants.CurrentUserKey)
		//if !exists {
		//	logging.Error(errs.NoUserToAuthenticate)
		//	response.ErrorResponse(context, http.StatusForbidden, http.StatusForbidden,
		//		errs.NoUserToAuthenticate)
		//	context.Abort()
		//}
		//currentUser, ok := val.(*dto.User)
		//if !ok {
		//	logging.Error(errs.InValidContextUser)
		//	response.ErrorResponse(context, http.StatusForbidden, http.StatusForbidden,
		//		errs.InValidContextUser)
		//	context.Abort()
		//}
	}
}
