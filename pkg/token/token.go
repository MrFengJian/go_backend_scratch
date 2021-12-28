package token

import (
	"backend_scratch/config"
	"backend_scratch/internal/constants"
	"backend_scratch/internal/db"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/errs"
	"backend_scratch/pkg/logging"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"time"
)

type customClaims struct {
	jwt.StandardClaims
	UserId int64 `json:"user_id"`
}

func IsTokenEffective(c *gin.Context, token string) bool {
	claims, err := parseToken(token)
	if err != nil {
		return false
	}
	user, err := db.GetUserById(claims.UserId)
	if err != nil {
		logging.Logger.Error("failed to check user holds this token", zap.Error(err))
		return false
	}
	if user == nil {
		logging.Logger.Error("user is deleted while check token")
		return false
	}
	c.Set(constants.CurrentUserKey, user)
	return true
}

func GenerateToken(user *dto.User) (string, error) {
	now := time.Now()
	claims := &customClaims{
		StandardClaims: jwt.StandardClaims{
			Issuer:    config.GetAppConfig().Token.JwtIssuerKey,
			ExpiresAt: now.Add(time.Minute * time.Duration(config.GetAppConfig().Token.ExpiredMinutes)).Unix(),
			IssuedAt:  now.Unix(),
		},
		UserId: user.Id,
	}
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims
	tokenString, err := token.SignedString([]byte(config.GetAppConfig().Token.JwtSignKey))
	if err != nil {
		logging.SugarLogger.Errorf("failed to generate token %v", err)
		return "", errors.Wrap(err, errs.FailedToGenerateToken)
	}
	return tokenString, nil
}

func parseToken(tokenString string) (*customClaims, error) {
	claims := &customClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (signKey interface{}, err error) {
		//验证iss发布者
		checkIss := token.Claims.(*customClaims).VerifyIssuer(config.GetAppConfig().Token.JwtIssuerKey, false)
		if !checkIss {
			return token, errs.IssuerNotMatchError
		}
		return []byte(config.GetAppConfig().Token.JwtSignKey), nil
	})
	if token == nil {
		return nil, errs.InvalidTokenError
	}
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&jwt.ValidationErrorMalformed != 0 {
				return nil, errs.MalformedTokenError
			} else if ve.Errors&jwt.ValidationErrorNotValidYet != 0 {
				return nil, errs.NotValidYetTokenError
			} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
				// 如果 TokenExpired ,只是过期（格式都正确），我们认为他是有效的，接下可以允许刷新操作
				return nil, errs.TokenExpiredError
			} else {
				logging.SugarLogger.Errorf("failed to check token:[%v]", err)
				return nil, errs.InvalidTokenError
			}
		} else {
			logging.SugarLogger.Errorf("unknown error break token parse:[%v]", err)
			return nil, errs.InvalidTokenError
		}
	}
	if token.Valid {
		return claims, nil
	} else {
		return nil, errs.InvalidTokenError
	}
}
