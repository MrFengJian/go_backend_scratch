package roles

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

type roleResponse struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	State     int    `json:"state"`
}

// ListRoles
// @Summary 角色列表
// @Description 角色列表
// @Tags    角色
// @Param   page    query    int   false        "query data by page,page number,default to 0"
// @Param   page_size   query    int     false        "max data items in one query ,i.e. page size,default to 10"
// @Produce json
// @Success 200 {object} code.PagedResponse
// @Router /roles [get]
// @Security Bearer
func ListRoles() core.HandlerFunc {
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
		if params.PageSize == 0 {
			params.PageSize = 10
		}
		if params.Page < 0 {
			params.Page = 0
		}
		roles, total, err := db.ListRoles(c, params.Page, params.PageSize)
		if err != nil {
			logging.Error("failed to list roles ", zap.Error(err))
			c.AbortWithError(
				core.Error(
					http.StatusBadRequest,
					code.AdminLoginError,
					code.Text(code.AdminLoginError)).WithError(err),
			)
			return
		}
		res := make([]*roleResponse, len(roles))
		for i, item := range roles {
			res[i] = &roleResponse{
				Id:        item.Id,
				Name:      item.Name,
				State:     item.State,
				CreatedAt: item.CreatedAt.Format(timeutil.CSTLayout),
			}
		}
		c.Payload(&code.PagedResponse{
			Data:  res,
			Total: total,
		})
	}
}
