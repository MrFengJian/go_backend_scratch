package users

import (
	"backend_scratch/internal/core"
)

// Logout
// @Summary 登出当前会话
// @Description logout to force token expired
// @Tags    用户
// @Produce json
// @Success 200 {object} code.Response
// @Router /users/logout [delete]
// @Security Bearer
func Logout() core.HandlerFunc {
	return func(c core.Context) {
		// TODO: 清理缓存等信息
		c.Payload(nil)
	}
}
