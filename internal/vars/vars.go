package vars

import (
	"log"
	"os"
)

// BasePath 应用目录
var BasePath string

// SuccessCode 正常响应
var SuccessCode = 200

func init() {
	// 为全局变量设置值
	if pwd, err := os.Getwd(); err == nil {
		BasePath = pwd
	} else {
		log.Fatal("failed to get app base path", err)
	}
}
