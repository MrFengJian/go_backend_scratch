package tools

import (
	"backend_scratch/pkg/logging"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/pbkdf2"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// GenerateRandomString 生成随机字符串
func GenerateRandomString(l int) string {
	str := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	temp := []byte(str)
	result := make([]byte, 0)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < l; i++ {
		result = append(result, temp[r.Intn(len(temp))])
	}
	return string(result)
}

func GenerateHashPassword(password string) string {
	salt := GenerateRandomString(8)
	return innerHashPassword("pbkdf2:sha256:50000", salt, password)
}

func innerHashPassword(method, salt, plainText string) string {
	parts := strings.Split(method, ":")
	if len(parts) != 3 {
		logging.Logger.Warn("invalid hash method ")
		return plainText
	}
	if parts[0] == "pbkdf2" && parts[1] == "sha256" {
		iterations, err := strconv.Atoi(parts[2])
		if err != nil {
			logging.Logger.Warn("invalid iterations")
			return plainText
		}
		digest := sha256.New     // digest 算法，使用 sha256
		pwd := []byte(plainText) // 用户设置的原始密码
		dk := pbkdf2.Key(pwd, []byte(salt), iterations, 32, digest)
		hashStr := hex.EncodeToString(dk)
		return fmt.Sprintf("%s:%s:%s$%s$%s", "pbkdf2", "sha256",
			strconv.FormatInt(int64(iterations), 10), string(salt), hashStr)
	} else {
		return plainText
	}

}

func CompareHashPassword(password, encryptPassword string) bool {
	parts := strings.Split(encryptPassword, "$")
	if len(parts) != 3 {
		return false
	}
	method, salt, hashStr := parts[0], parts[1], parts[2]
	newPass := innerHashPassword(method, salt, password)
	return strings.Split(newPass, "$")[2] == hashStr
}
