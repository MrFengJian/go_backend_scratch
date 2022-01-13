package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/pass"
	"backend_scratch/pkg/timeutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
)

type createUserRequest struct {
	Username string `json:"username" binding:"required,min=4"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required,min=2"`
}

// CreateUser
// @Summary 添加用户
// @Description 添加用户
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   role     body    createUserRequest     true        "create user request"
// @Success 200 {object} userResponse
// @Router /users [post]
// @Security Bearer
func CreateUser() core.HandlerFunc {
	return func(c core.Context) {
		request := &createUserRequest{}
		if err := c.ShouldBindJSON(&request); err != nil {
			logging.Errorf("invalid create body [%v]", err)
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.ParamBindError,
					validation.Error(err)).WithError(err),
			)
			return
		}
		userDb, err := db.GetUser(c, request.Username)
		if err != nil {
			logging.Error("failed to check user name", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusNotFound,
					code.UserCreateError,
					code.Text(code.UserCreateError)).WithError(err),
			)
			return
		}

		if userDb != nil {
			logging.Errorf("user with name %s exists", request.Username)
			c.AbortWithError(
				core.Error(
					http.StatusConflict,
					code.UserCreateError,
					code.Text(code.UserCreateError)).WithError(errors.New("user exists")),
			)
			return
		}

		roleDb, err := db.GetRoleByName(c, request.Role)
		if err != nil {
			logging.Error("failed to check user role", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserCreateError,
					code.Text(code.UserCreateError)).WithError(errors.WithStack(err)),
			)
			return
		}
		if roleDb == nil {
			logging.Error("user's role is not exist")
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.UserCreateError,
					code.Text(code.UserCreateError)).WithError(errors.New("user's role is not exist")),
			)
			return
		}

		userDb = new(dto.User)
		userDb.Username = request.Username
		userDb.Password = pass.GenerateHashPassword(request.Password)
		userDb.Role = request.Role
		if err := db.CreateUser(c, userDb); err != nil {
			logging.Error("failed to create user", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusInternalServerError,
					code.UserCreateError,
					code.Text(code.UserCreateError)).WithError(errors.WithStack(err)),
			)
			return
		}

		c.Payload(userResponse{
			Id:        userDb.Id,
			Username:  userDb.Username,
			Role:      userDb.Role,
			CreatedAt: userDb.CreatedAt.Format(timeutil.CSTLayout),
		})

	}

}
