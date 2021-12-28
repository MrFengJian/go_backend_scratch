package err_handle

import (
	"backend_scratch/internal/models/response"
	"backend_scratch/pkg/logging"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ErrorHandle(c *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			logging.Errorf("unexpected err breaks api %v", err)
			response.ErrorResponse(c, http.StatusInternalServerError, 9999, "unexpected error")
		}
	}()
	c.Next()
}
