package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// EncryptPassword 使用 HMAC-SHA256 加密密码，返回十六进制字符串
// password: 明文密码
// secret: 加密密钥
// 返回: HMAC-SHA256 的十六进制字符串
func EncryptPassword(password string, secret string) string {
	// 创建 HMAC 实例，使用 SHA256 哈希算法和密钥
	h := hmac.New(sha256.New, []byte(secret))

	// 写入密码数据
	h.Write([]byte(password))

	// 计算 HMAC 并转换为十六进制字符串
	return hex.EncodeToString(h.Sum(nil))
}

// Base64Encode 对字符串进行 Base64 编码
// s: 要编码的字符串
// 返回: Base64 编码后的字符串
func Base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// Base64Decode 对 Base64 编码的字符串进行解码
// s: Base64 编码的字符串
// 返回: 解码后的字符串和可能的错误
func Base64Decode(s string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
