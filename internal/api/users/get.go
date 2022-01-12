package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type idPathParams struct {
	Id int64 `uri:"id" binding:"required"`
}

// GetUser
// @Summary get user by id
// @Description get user by id
// @Tags    用户
// @Param   id    path    int64   true        "user's id"
// @Produce json
// @Success 200 {object} userResponse
// @Router /users/{id} [get]
// @Security Bearer
func GetUser() core.HandlerFunc {
	return func(c core.Context) {
		params := idPathParams{}
		if err := c.ShouldBindURI(&params); err != nil {
			logging.Errorf("invalid id params", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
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
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(err),
			)
			return
		}
		if user == nil {
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(errors.New("user is not found")),
			)
			return
		}
		c.Payload(userResponse{
			Id:        user.Id,
			Username:  user.Username,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format(timeutil.CSTLayout),
		})
	}
}
