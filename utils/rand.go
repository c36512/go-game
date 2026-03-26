package utils

import (
	cryrand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"

	"github.com/google/uuid"
)

var letters = []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func RandString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
}

func RandHexString(bytesLen int) string {
	b := make([]byte, bytesLen)
	_, err := cryrand.Read(b)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func RandUuidString() string {
	id, _ := uuid.NewUUID()
	return id.String()
}

func RandUpperAlphaNum(n int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	if _, err := cryrand.Read(b); err != nil {
		return ""
	}
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return string(b)
}
