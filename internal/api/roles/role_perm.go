package roles

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/my_casbin"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type addPermissionsRequest struct {
	Permissions []permission `json:"permissions" binding:"required,min=1"`
}

type permission struct {
	Url    string `json:"url" binding:"required"`    // 接口URL
	Method string `json:"method" binding:"required"` // 接口请求方法
}

type idPathParams struct {
	Id int64 `uri:"id" binding:"required"`
}

// AddRolePerm
// @Summary 添加角色接口权限
// @Description 添加角色接口权限
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   id    path    int64   true        "role's id"
// @Param   permissions     body    []permission     true        "role permission request body"
// @Success 200 {object} code.Response
// @Router /roles/:id/permissions [put]
// @Security Bearer
func AddRolePerm() core.HandlerFunc {
	return func(c core.Context) {
		request := &addPermissionsRequest{}
		if err := c.ShouldBindJSON(&request); err != nil {
			logging.Errorf("invalid role permission body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}
		params := idPathParams{}
		if err := c.ShouldBindURI(&params); err != nil {
			logging.Errorf("invalid id params", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.RoleInfoError,
					validation.Error(err)).WithError(errors.New("id param is not found")),
			)
			return
		}
		roleDb, err := db.GetRoleById(c, params.Id)
		if err != nil {
			logging.Error("failed to get role by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.RoleInfoError,
					code.Text(code.RoleInfoError)).WithError(err),
			)
			return
		}

		if roleDb == nil {
			logging.Error("role is not found")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.RoleInfoError,
					code.Text(code.UserInfoError)).WithError(errors.New("role is not found")),
			)
			return
		}

		permissions := make([][]string, 0)
		for _, item := range request.Permissions {
			permissions = append(permissions, []string{
				roleDb.Name, item.Url, item.Method,
			})
		}
		if err = my_casbin.AddRolePermissions(permissions); err != nil {
			logging.Error("failed to update role permission", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.RoleInfoError,
					code.Text(code.RoleInfoError)).WithError(err),
			)
			return
		}
		c.Payload(roleDb.Name)

	}

}
