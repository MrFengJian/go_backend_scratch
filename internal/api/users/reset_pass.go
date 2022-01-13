package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/pass"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type adminResetPassRequest struct {
	UserId   int64  `json:"user_id" form:"user_id" binding:"required"`                // 用户ID
	Password string `json:"password" form:"password" binding:"required,max=12,min=6"` // 用户的新密码
}

// AdminResetPassword
// @Summary 管理员重置任意用户密码
// @Description 管理员重置任意用户密码
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   reset     body    adminResetPassRequest     true        "reset pass body"
// @Success 200 {object} code.Response
// @Router /users/admin_reset_pwd [put]
// @Security Bearer
func AdminResetPassword() core.HandlerFunc {
	return func(c core.Context) {
		request := &adminResetPassRequest{}
		if err := c.ShouldBindJSON(request); err != nil {
			logging.Errorf("invalid reset pwd body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}

		userDb, err := db.GetUserById(c, request.UserId)
		if err != nil {
			logging.Error("failed to get user by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(err),
			)
			return
		}

		if userDb == nil {
			logging.Error("user is not found")
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(errors.New("user is not found")),
			)
			return
		}

		if err = db.UpdateUserPass(c, request.UserId, request.Password); err != nil {
			logging.Error("failed to update user password", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(errors.New("db update error")),
			)
			return
		}
		c.Payload(userDb.Username)
	}
}

type selfResetPassRequest struct {
	Password    string `json:"password" form:"password" binding:"required"`                      // 原密码
	NewPassword string `json:"new_password" form:"new_password" binding:"required,max=12,min=6"` // 新密码
}

// ResetSelfPassword
// @Summary 用户重置自身密码
// @Description 用户重置自身密码
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   reset     body    selfResetPassRequest     true        "reset pass body"
// @Success 200 {object} code.Response
// @Router /users/reset_pwd [put]
// @Security Bearer
func ResetSelfPassword() core.HandlerFunc {
	return func(c core.Context) {

		request := &selfResetPassRequest{}
		if err := c.ShouldBindJSON(request); err != nil {
			logging.Errorf("invalid reset pwd body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}

		currrentUser := c.CurrentUser()
		userDb, err := db.GetUserById(c, currrentUser.Id)
		if err != nil {
			logging.Error("failed to get user by id", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(err),
			)
			return
		}

		if userDb == nil {
			logging.Error("user is not found")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(errors.New("user is not found")),
			)
			return
		}

		if !pass.CompareHashPassword(request.Password, userDb.Password) {
			logging.Debug("password not matched")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(errors.New("password mismatch")),
			)
			return
		}

		if err = db.UpdateUserPass(c, currrentUser.Id, request.NewPassword); err != nil {
			logging.Error("failed to update user password", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserResetPwdError,
					code.Text(code.UserResetPwdError)).WithError(errors.New("db update error")),
			)
			return
		}
		c.Payload(userDb.Username)
	}
}
