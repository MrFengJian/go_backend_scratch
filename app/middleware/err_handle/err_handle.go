package err_handle

import (
	"backend_scratch/app/logging"
	"backend_scratch/global/models/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ErrorHandle(c *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			logging.SugarLogger.Errorf("unexpected err breaks api %v", err)
			response.ErrorResponse(c, http.StatusInternalServerError, 9999, "unexpected error")
		}
	}()
	c.Next()
}
