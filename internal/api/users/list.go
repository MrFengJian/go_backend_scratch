package users

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/db"
	"backend_scratch/internal/models/request"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/timeutil"
	"go.uber.org/zap"
	"net/http"
)

type userResponse struct {
	Id        int64  `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role,omitempty"`
	CreatedAt string `json:"created_at"`
}

// ListUsers
// @Summary 用户列表
// @Description list users that current user can handle
// @Tags    用户
// @Param   page    query    int   false        "query data by page,page number,default to 0"
// @Param   page_size   query    int     false        "max data items in one query ,i.e. page size,default to 10"
// @Produce json
// @Success 200 {object} code.PagedResponse
// @Router /users [get]
// @Security Bearer
func ListUsers() core.HandlerFunc {
	return func(c core.Context) {
		params := request.PageQuery{}
		if err := c.ShouldBindQuery(&params); err != nil {
			logging.Error("invalid query params", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					validation.Error(err)).WithError(err),
			)
			return
		}
		if params.Page < 0 {
			params.Page = 0
		}
		if params.PageSize == 0 {
			params.PageSize = 10
		}
		users, total, err := db.ListUsers(c, params.Page, params.PageSize)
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
				Role:      user.Role,
				CreatedAt: user.CreatedAt.Format(timeutil.CSTLayout),
			}
		}
		c.Payload(&code.PagedResponse{
			Data:  res,
			Total: total,
		})
	}
}
