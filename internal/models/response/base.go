package response

import (
	"backend_scratch/config"
	"backend_scratch/internal/vars"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Result struct {
	Data    interface{} `json:"data,omitempty"`
	Success bool        `json:"success"`
	Code    int         `json:"code,omitempty"`
	Message string      `json:"message,omitempty"`
}

type pagedResponse struct {
	Data   interface{} `json:"data"`
	Total  int64       `json:"total"`
	Marker string      `json:"marker"`
}

// PagedResponse 预期data是一个数组，marker为下次查询的起始ID
func PagedResponse(c *gin.Context, total int64, marker string, data interface{}) {
	pagedRes := pagedResponse{
		Data:   data,
		Total:  total,
		Marker: marker,
	}
	res := Result{
		Data:    pagedRes,
		Success: true,
		Code:    vars.SuccessCode,
	}
	json(c, http.StatusOK, res)
}

func OkResponse(c *gin.Context, data interface{}) {
	SuccessResponse(c, http.StatusOK, data)
}

func SuccessResponse(c *gin.Context, httpCode int, data interface{}) {
	res := Result{
		Data:    data,
		Success: true,
		Code:    vars.SuccessCode,
	}
	json(c, httpCode, res)
}

func OkError(c *gin.Context, errorCode int, errMsg string) {
	ErrorResponse(c, http.StatusOK, errorCode, errMsg)
}

func ErrorResponse(c *gin.Context, httpCode int, errorCode int, errMsg string) {
	res := Result{
		Code:    errorCode,
		Message: errMsg,
		Success: false,
	}
	c.JSON(httpCode, res)
}

func json(c *gin.Context, httpCode int, res interface{}) {
	if config.GetAppConfig().Debug.PrettyResponse {
		c.IndentedJSON(httpCode, res)
	} else {
		c.JSON(httpCode, res)
	}
}
