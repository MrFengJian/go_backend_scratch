package roles

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

// DeleteRole
// @Summary 删除角色
// @Description 删除角色
// @Tags    用户
// @Param   id    path    int64   true        "user's id"
// @Produce json
// @Success 200 {object} code.Response
// @Router /roles/{id} [delete]
// @Security Bearer
func DeleteRole() core.HandlerFunc {
	return func(c core.Context) {
		// TODO: 清理缓存中的信息
		params := idPathParams{}
		if err := c.ShouldBindURI(&params); err != nil {
			logging.Errorf("invalid id params", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.RoleDeleteError,
					validation.Error(err)).WithError(errors.New("id param is not found")),
			)
			return
		}
		role, err := db.GetRoleById(c, params.Id)
		if err != nil {
			logging.Error("failed to get role by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.RoleDeleteError,
					code.Text(code.RoleDeleteError)).WithError(err),
			)
			return
		}
		if role == nil {
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.RoleDeleteError,
					code.Text(code.RoleDeleteError)).WithError(errors.New("role is not found")),
			)
			return
		}

		count, err := db.CountUserByRole(c, role.Name)
		if err != nil {
			logging.Error("failed to check role's users ", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.ServerError,
					code.Text(code.ServerError)).WithError(err),
			)
		}
		if count > 0 {
			logging.Warnf("role %s is bind with users,can't delete", role.Name)
			c.AbortWithError(
				core.Error(
					http.StatusConflict,
					code.RoleDeleteError,
					code.Text(code.RoleDeleteError)).WithError(err),
			)
		}

		if err = db.DeleteRoleById(c, params.Id); err != nil {
			logging.Error("failed to delete role by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.ServerError,
					code.Text(code.ServerError)).WithError(err),
			)
			return
		}
		c.Payload(role.Name)
	}
}
