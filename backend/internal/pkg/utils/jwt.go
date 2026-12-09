package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义JWT载荷 用于生成JWT字符串
//
//	MyClaims 自定义 JWT 载荷：标准 Claims + 业务字段（user_id / username）
type MyClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// 生成JWT所需 secret密钥 issuer签发者 expireHours 有效期（小时）和  业务字段（user_id / username）以及确定归属
func GenerateToken(secret, issuer string, userID uint, username string, expireHours int) (string, int64, error) {
	// 计算过期时间戳
	var now = time.Now()
	var expireAt = now.Add(time.Duration(expireHours) * time.Hour)
	// 创建JWT所需Claims
	var claims = MyClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,                       // 签发者
			ExpiresAt: jwt.NewNumericDate(expireAt), // 过期时间
			IssuedAt:  jwt.NewNumericDate(now),      // 签发时间
		},
	}
	// 生成token
	var token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 签名token
	var signed, err = token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}
	return signed, expireAt.Unix(), nil
}

var (
	ErrTokenInvalid = errors.New("token 无效")  // 密钥错误/格式错误 → ErrTokenInvalid
	ErrTokenExpired = errors.New("token 已过期") // 已过期           → ErrTokenExpired
)

// ParseToken 解析并校验 JWT（验签 + 过期由库完成）。
// 成功返回 *MyClaims（含 user_id / username）；失败返回 ErrTokenInvalid 或 ErrTokenExpired。
func ParseToken(secret, tokenStr string) (*MyClaims, error) {
	// 1. 解析 token 字符串：
	//    - 第二个参数 &MyClaims{}：告诉库用这个结构体接 payload
	//    - 第三个参数是回调：库验签前会问你「密钥是什么」；这里顺便校验算法必须是 HMAC（HS256）
	var token, err = jwt.ParseWithClaims(tokenStr, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 签发只用 HS256，解析时也只接受 HMAC，对不上就拒绝
		// 检查：这个 token 用的签名算法是不是 HMAC 系列
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrTokenInvalid
		}
		// 把密钥交给库做 HMAC 验签（必须是 []byte）
		return []byte(secret), nil
	})

	// 2. 解析/验签失败：区分「过期」和「其它无效」（密钥错、格式坏、算法不对等）
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	// 3. 从通用 Claims 断言回我们的 MyClaims，并确认 token.Valid
	// 返回 claims = 校验通过后，把里面的身份信息交给上层用
	claims, ok := token.Claims.(*MyClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}
