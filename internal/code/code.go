package code

import (
	"backend_scratch/internal/constants"
	_ "embed"
)

// Response 统一返回结构
type Response struct {
	Code    int         `json:"code"`              // 业务码
	Message string      `json:"message,omitempty"` // 描述信息
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
}

type PagedResponse struct {
	Data   interface{} `json:"data,omitempty"`
	Total  int64       `json:"total"`
	Marker string      `json:"marker"`
}

const (
	ServerError        = 10101
	TooManyRequests    = 10102
	ParamBindError     = 10103
	AuthorizationError = 10104
	UrlSignError       = 10105
	CacheSetError      = 10106
	CacheGetError      = 10107
	CacheDelError      = 10108
	CacheNotExist      = 10109
	ResubmitError      = 10110
	HashIdsEncodeError = 10111
	HashIdsDecodeError = 10112
	RBACError          = 10113
	RedisConnectError  = 10114
	MySQLConnectError  = 10115
	WriteConfigError   = 10116
	SendEmailError     = 10117
	MySQLExecError     = 10118
	GoVersionError     = 10119
	SocketConnectError = 10120
	SocketSendError    = 10121

	// AdminLoginError 用户接口异常
	AdminLoginError = 10200
)

func Text(code int) string {
	lang := constants.ZhCN

	if lang == constants.ZhCN {
		return zhCNText[code]
	}

	if lang == constants.EnUS {
		return enUSText[code]
	}

	return zhCNText[code]
}
