package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/models/request"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"go.uber.org/zap"
	"net/http"
)

type userResponse struct {
	Id        int64  `json:"id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at"`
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
func ListUsers() core.HandlerFunc {
	return func(c core.Context) {
		params := request.PageQuery{}
		if err := c.ShouldBindQuery(&params); err != nil {
			logging.Error("invalid query params", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(err),
			)
			return
		}
		if params.Limit == 0 {
			params.Limit = 10
		}
		users, total, err := db.ListUsers(c, params.Marker, params.Limit)
		if err != nil {
			logging.Error("failed to list users ", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(err),
			)
			return
		}
		res := make([]*userResponse, len(users))
		for i, user := range users {
			res[i] = &userResponse{
				Id:        user.Id,
				Username:  user.Username,
				CreatedAt: user.CreatedAt.Format(timeutil.CSTLayout),
			}
		}
		c.Payload(&code.PagedResponse{
			Marker: params.Marker,
			Data:   users,
			Total:  total,
		})
	}
}
