package constants

const (
	MachineId = 1024

	// HeaderSignToken 签名验证 Token，Header 中传递的参数
	HeaderSignToken = "Authorization"

	// HeaderSignTokenDate 签名验证 Date，Header 中传递的参数
	HeaderSignTokenDate = "Authorization-Date"

	// ZhCN 简体中文 - 中国
	ZhCN = "zh-cn"

	// EnUS 英文 - 美国
	EnUS = "en-us"
)

const (
	DefaultPassword = "password"
	DefaultAdmin    = "admin"
	DefaultUserRole = "user"

	StateNormal   = 0
	StateLocked   = 1
	StateDisabled = 2
)
