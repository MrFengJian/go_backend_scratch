package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"net/http"
)

type userInfoResponse struct {
	Id        int64    `json:"user_id"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles,omitempty"`
	CreatedAt string   `json:"created_at"`
}

// CurrentUserInfo godoc
// @Summary get current user info
// @Description get current user info
// @Tags    用户
// @Produce json
// @Success 200 {object} userInfoResponse
// @Router /users/info [get]
// @Security ApiKeyAuth
func CurrentUserInfo() core.HandlerFunc {
	return func(c core.Context) {
		currentUser := c.CurrentUser()
		if currentUser == nil {
			logging.Error("can't get user from context")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(errors.New("user is not found in context")),
			)
			return
		}
		res := userInfoResponse{
			Id:        currentUser.Id,
			Username:  currentUser.Username,
			Roles:     []string{"admin"},
			CreatedAt: currentUser.CreatedAt.Format(timeutil.CSTLayout),
		}
		// 包含菜单权限，操作权限等等
		c.Payload(res)
	}
}
