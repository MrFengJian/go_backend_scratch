package permission

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/my_casbin"
	"backend_scratch/pkg/logging"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

func CheckPermission() core.HandlerFunc {
	return func(c core.Context) {

		// 在auth后面，进行权限校验
		currentUser := c.CurrentUser()
		if currentUser == nil {
			logging.Error("no users in context")
			c.AbortWithError(
				core.Error(
					http.StatusUnauthorized,
					code.AuthorizationError,
					code.Text(code.AuthorizationError)).WithError(errors.New("no user in context")),
			)
		}
		// 资源
		op := c.Request().RequestURI
		// 操作
		action := c.Request().Method
		permitted := false
		for _, role := range currentUser.Roles {
			// 角色
			sub := role
			logging.Infof("check %s %s %s", sub, op, action)
			ok, err := my_casbin.GetEnforcer().Enforce(sub, op, action)
			if err != nil {
				logging.Error("failed to check permission", zap.Error(err))
				c.AbortWithError(
					core.Error(
						http.StatusUnauthorized,
						code.AuthorizationError,
						code.Text(code.AuthorizationError)).WithError(errors.New("failed to check permission")),
				)
			}
			if ok {
				permitted = true
				break
			}
		}
		if !permitted {
			logging.Errorf("no permission to call %s:%s", op, action)
			c.AbortWithError(
				core.Error(
					http.StatusForbidden,
					code.RBACError,
					code.Text(code.RBACError)).WithError(errors.New("has no permission")),
			)
		}
	}
}
