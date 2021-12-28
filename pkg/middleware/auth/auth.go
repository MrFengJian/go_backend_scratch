package auth

import (
	"backend_scratch/internal/errs"
	"backend_scratch/internal/models/response"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/token"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strings"
)

type headerParams struct {
	Authorization string `header:"Authorization"`
}

func CheckAuth() gin.HandlerFunc {
	return func(context *gin.Context) {
		//  模拟验证token
		headerParams := headerParams{}

		//  推荐使用 ShouldBindHeader 方式获取头参数
		if err := context.ShouldBindHeader(&headerParams); err != nil {
			logging.SugarLogger.Error(errs.FailedBindAuthorizationHeader, zap.Error(err))
			context.Abort()
		}

		if headerParams.Authorization != "" {
			parts := strings.Split(headerParams.Authorization, " ")
			if len(parts) == 2 {
				//
				tokenIsEffective := token.IsTokenEffective(context, parts[1])
				if tokenIsEffective {
					context.Next()
				} else {
					response.ErrorResponse(context, http.StatusUnauthorized, http.StatusUnauthorized,
						errs.TokenIsNotEffective)
					//终止执行
					context.Abort()
				}
			} else {
				response.ErrorResponse(context, http.StatusUnauthorized, http.StatusUnauthorized,
					errs.InvalidAuthorizationHeaderError)
				//终止执行
				context.Abort()
			}
		} else {
			response.ErrorResponse(context, http.StatusUnauthorized, http.StatusUnauthorized,
				errs.NoAuthorizationHeaderError)
			context.Abort()
		}

	}
}
