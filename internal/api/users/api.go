package users

import (
	"backend_scratch/internal/constants"
	"backend_scratch/internal/db"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/errs"
	"backend_scratch/internal/models/request"
	"backend_scratch/internal/models/response"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/token"
	"backend_scratch/pkg/tools"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Login godoc
// @Summary login to get access token
// @Description login to get access token
// @Tags    用户
// @Accept  json
// @Produce json
// @Param   login     body    models.LoginBody     true        "login request body"
// @Success 200 {object} models.Result
// @Router /users/login [post]
func Login(c *gin.Context) {
	params := &request.LoginBody{}
	if err := c.ShouldBindJSON(params); err != nil {
		logging.SugarLogger.Errorf("invalid login body [%v]", err)
		response.OkError(c, errs.InvalidLoginBodyCode, errs.InvalidRequestBody)
		return
	}
	user, err := db.GetUser(params.Username)
	if err != nil {
		logging.Logger.Error("failed to get user by username", zap.Error(err))
		response.OkError(c, errs.FailedGetUserCode, "failed to get user")
		return
	}
	if user == nil {
		logging.Logger.Error("user is not found")
		response.OkError(c, errs.UserNotFoundCode, errs.UserNotFound)
		return
	}
	if !tools.CompareHashPassword(params.Password, user.Password) {
		logging.Logger.Debug("password not matched")
		response.OkError(c, errs.PassNotMatchCode, errs.PassNotMatch)
		return
	}
	tokenString, err := token.GenerateToken(user)
	if err != nil {
		logging.SugarLogger.Errorf("failed to generate token for user %s [%v]", user.Username, err)
		response.OkError(c, errs.FailedLoginCode, "failed to login user")
		return
	}
	response.OkResponse(c, response.NewLoginResponse(user, tokenString))
}

// Logout godoc
// @Summary logout to force token expired
// @Description logout to force token expired
// @Tags    用户
// @Produce json
// @Success 200 {object} models.Result
// @Router /users/logout [delete]
// @Security ApiKeyAuth
func Logout(c *gin.Context) {
	response.OkResponse(c, nil)
}

// ListUsers godoc
// @Summary list users that current user can handle
// @Description list users that current user can handle
// @Tags    用户
// @Param   marker    query    string   false        "query users which id > marker,default to 0"
// @Param   limit     query    int     false        "max users in one query ,default to 10"
// @Produce json
// @Success 200 {object} models.Result
// @Router /users [get]
// @Security ApiKeyAuth
func ListUsers(c *gin.Context) {
	params := request.PageQuery{}
	if err := c.ShouldBindQuery(&params); err != nil {
		logging.SugarLogger.Error("invalid query params", err)
		response.OkError(c, errs.QueryParamInvalidCode, "query param is not valid")
		return
	}
	if params.Limit == 0 {
		params.Limit = 10
	}
	users, total, err := db.ListUsers(params.Marker, params.Limit)
	if err != nil {
		logging.Logger.Error("failed to list users ", zap.Error(err))
		response.OkError(c, errs.FailedToListUsersCode, errs.FailedToListUsers)
		return
	}
	response.PagedResponse(c, total, params.Marker, users)
}

// GetUser godoc
// @Summary get user by id
// @Description get user by id
// @Tags    用户
// @Param   id    path    int64   true        "user's id"
// @Produce json
// @Success 200 {object} models.Result
// @Router /users/{id} [get]
// @Security ApiKeyAuth
func GetUser(c *gin.Context) {
	params := request.IdPathParams{}
	if err := c.ShouldBindUri(&params); err != nil {
		logging.SugarLogger.Error("invalid id params", err)
		response.OkError(c, errs.IdParamNotFoundCode, "id param is not found")
		return
	}
	user, err := db.GetUserById(params.Id)
	if err != nil {
		logging.Logger.Error("failed to get user by id", zap.Error(err))
		return
	}
	if user == nil {
		response.OkError(c, errs.UserNotFoundCode, "user is not found")
		return
	}
	response.OkResponse(c, response.NewUserResponse(user))
}

// CurrentUserInfo godoc
// @Summary get current user info
// @Description get current user info
// @Tags    用户
// @Produce json
// @Success 200 {object} models.Result
// @Router /users/info [get]
// @Security ApiKeyAuth
func CurrentUserInfo(c *gin.Context) {
	currentUser := currentUserFromContext(c)
	if currentUser == nil {
		logging.SugarLogger.Error("can't get user from context")
		response.OkError(c, errs.FailedGetUserCode, "user is not found")
	}
	response.OkResponse(c, response.NewUserResponse(currentUser))
}

func currentUserFromContext(c *gin.Context) *dto.User {
	value, exists := c.Get(constants.CurrentUserKey)
	if !exists {
		return nil
	}

	user, ok := value.(*dto.User)
	if !ok {
		logging.Logger.Error("context can't provide current user")
		return nil
	}
	return user
}
