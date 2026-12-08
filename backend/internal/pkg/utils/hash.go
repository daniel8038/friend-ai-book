package utils

import "golang.org/x/crypto/bcrypt"

// bcrypto 加密封装

func HashPassword(password string) (string, error) {
	// 把明文密码做成 bcrypt 哈希
	// param1 password  明文，要先转 []byte
	// param2 cost 计算强度，越大越慢越安全；常用 bcrypt.DefaultCost（10）
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), err
}

// 检查密码 HASH比较
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
