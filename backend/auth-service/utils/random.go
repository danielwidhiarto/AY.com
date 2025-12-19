package utils

import (
	"math/rand"
	"time"
)

func GenerateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	return RandomDigits(6)
}

func RandomDigits(length int) string {
	digits := "0123456789"
	code := ""
	for i := 0; i < length; i++ {
		code += string(digits[rand.Intn(len(digits))])
	}
	return code
}
