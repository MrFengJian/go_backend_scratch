package auth

import (
	"backend_scratch/internal/code"
	"backend_scratch/internal/constants"
	"backend_scratch/internal/core"
	"backend_scratch/internal/models/proposal"
	"backend_scratch/internal/token"
	"backend_scratch/pkg/logging"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"net/http"
	"strings"
)

func CheckAuth(c core.Context) (*proposal.CurrentUser, core.BusinessError) {
	tokenHeader := c.GetHeader(constants.HeaderSignToken)
	if tokenHeader == "" {
		logging.Error("no token in request", zap.Error(errors.New("no authorization token")))
		return nil, core.Error(
			http.StatusUnauthorized,
			code.AuthorizationError,
			code.Text(code.AuthorizationError)).WithError(errors.New("no authorization header"))
	}
	parts := strings.Split(tokenHeader, " ")
	if len(parts) == 2 {
		//
		user, tokenIsEffective := token.IsTokenEffective(c, parts[1])
		if tokenIsEffective {
			return &proposal.CurrentUser{
				Id:       user.Id,
				Username: user.Username,
				Role:     user.Role,
				Roles:    []string{user.Role},
			}, nil
		} else {
			return nil, core.Error(
				http.StatusUnauthorized,
				code.AuthorizationError,
				code.Text(code.AuthorizationError)).WithError(errors.New("token expired"))
		}
	} else {
		logging.Error("invalid token in request", zap.Error(errors.New("invalid authorization token")))
		return nil, core.Error(
			http.StatusUnauthorized,
			code.AuthorizationError,
			code.Text(code.AuthorizationError)).WithError(errors.New("invalid authorization header"))
	}
}
