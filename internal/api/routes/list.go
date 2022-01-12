package routes

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/core"
	"backend_scratch/internal/models/request"
	"backend_scratch/internal/validation"
	"backend_scratch/pkg/logging"
	"go.uber.org/zap"
	"net/http"
)

// ListApis
// @Summary API接口列表
// @Description 查询所有已实现的API接口列表
// @Tags    API
// @Param   page    query    int   false        "query data by page,page number,default to 0"
// @Param   page_size   query    int     false        "max data items in one query ,i.e. page size,default to 10"
// @Produce json
// @Success 200 {object} code.PagedResponse
// @Router /routes [get]
// @Security Bearer
func ListApis() core.HandlerFunc {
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
		total := len(apis)
		var res []api
		if params.PageSize < 0 {
			res = apis
		} else {
			start := params.Page * params.PageSize
			res = apis[start : start+params.PageSize]
		}
		c.Payload(&code.PagedResponse{
			Data:  res,
			Total: int64(total),
		})
	}
}
