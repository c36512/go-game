package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TelegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
}

var ErrInvalidHash = errors.New("invalid telegram hash")
var ErrExpired = errors.New("telegram auth expired")

// =============================
// 🔐 对外暴露的核心函数
// =============================
func VerifyTelegramInitData(initData string, botToken string, maxAge time.Duration) (*TelegramUser, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, err
	}

	if !verifyHash(values, botToken) {
		return nil, ErrInvalidHash
	}

	if !verifyAuthDate(values, maxAge) {
		return nil, ErrExpired
	}

	return extractUser(values)
}

// =============================
// 2️⃣ 构造 data_check_string
// =============================
func buildDataCheckString(values url.Values) string {
	keys := make([]string, 0)

	for k := range values {
		if k == "hash" {
			continue
		}
		keys = append(keys, k)
	}

	sort.Strings(keys)

	var arr []string
	for _, k := range keys {
		arr = append(arr, k+"="+values.Get(k))
	}

	return strings.Join(arr, "\n")
}

// =============================
// 3️⃣ 生成 secretKey
// =============================
func generateSecretKey(botToken string) []byte {
	mac := hmac.New(sha256.New, []byte("WebAppData"))
	mac.Write([]byte(botToken))
	return mac.Sum(nil)
}

// =============================
// 4️⃣ 校验 hash
// =============================
func verifyHash(values url.Values, botToken string) bool {
	hash := values.Get("hash")
	dataCheckString := buildDataCheckString(values)
	secretKey := generateSecretKey(botToken)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))

	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(hash))
}

// =============================
// 5️⃣ 校验时间
// =============================
func verifyAuthDate(values url.Values, maxAge time.Duration) bool {
	authDateStr := values.Get("auth_date")
	authDate, err := strconv.ParseInt(authDateStr, 10, 64)
	if err != nil {
		return false
	}

	authTime := time.Unix(authDate, 0)
	return time.Since(authTime) <= maxAge
}

// =============================
// 6️⃣ 提取 user
// =============================
func extractUser(values url.Values) (*TelegramUser, error) {
	userStr := values.Get("user")
	var user TelegramUser

	if err := json.Unmarshal([]byte(userStr), &user); err != nil {
		return nil, err
	}

	return &user, nil
}
