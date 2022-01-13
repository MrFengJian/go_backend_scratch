package users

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

// DeleteUser
// @Summary 删除用户
// @Description 删除用户
// @Tags    用户
// @Param   id    path    int64   true        "user's id"
// @Produce json
// @Success 200 {object} code.Response
// @Router /users/{id} [delete]
// @Security Bearer
func DeleteUser() core.HandlerFunc {
	return func(c core.Context) {
		// TODO: 清理缓存中的信息
		params := idPathParams{}
		if err := c.ShouldBindURI(&params); err != nil {
			logging.Errorf("invalid id params", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserDeleteError,
					validation.Error(err)).WithError(errors.New("id param is not found")),
			)
			return
		}
		user, err := db.GetUserById(c, params.Id)
		if err != nil {
			logging.Error("failed to get user by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserDeleteError,
					code.Text(code.UserDeleteError)).WithError(err),
			)
			return
		}
		if user == nil {
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.UserDeleteError,
					code.Text(code.UserDeleteError)).WithError(errors.New("user is not found")),
			)
			return
		}
		if err = db.DeleteUserById(c, params.Id); err != nil {
			logging.Error("failed to delete user by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserDeleteError,
					code.Text(code.UserDeleteError)).WithError(err),
			)
			return
		}
		c.Payload(user.Username)

	}
}
