package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/token"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/pass"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	UserId    int64  `json:"user_id"`
	Username  string `json:"username"`
	Token     string `json:"token"`
	CreatedAt string `json:"created_at"`
}

// Login
// @Summary 用户登录
// @Description login to get access token
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   login     body    loginRequest     true        "login request body"
// @Success 200 {object} loginResponse
// @Router /users/login [post]
func Login() core.HandlerFunc {
	return func(c core.Context) {
		params := &loginRequest{}
		if err := c.ShouldBindJSON(params); err != nil {
			logging.Errorf("invalid login body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}
		user, err := db.GetUser(c, params.Username)
		if err != nil {
			logging.Error("failed to get user by username", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(err),
			)
			return
		}
		if user == nil {
			logging.Error("user is not found")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(errors.New("user is not found")),
			)
			return
		}
		if !pass.CompareHashPassword(params.Password, user.Password) {
			logging.Debug("password not matched")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(errors.New("password mismatch")),
			)
			return
		}
		tokenString, err := token.GenerateToken(user)
		if err != nil {
			logging.Errorf("failed to generate token for user %s [%v]", user.Username, err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(errors.New("password mismatch")),
			)
			return
		}
		c.Payload(loginResponse{
			UserId:    user.Id,
			Username:  user.Username,
			Token:     tokenString,
			CreatedAt: user.CreatedAt.Format(timeutil.CSTLayout),
		})
	}
}
