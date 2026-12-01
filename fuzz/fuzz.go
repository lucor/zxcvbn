package fuzz

import (
	"go.lucor.dev/zxcvbn"
)

// Fuzz is used to run https://github.com/dvyukov/go-fuzz
func Fuzz(data []byte) int {
	password := string(data)

	_, _ = zxcvbn.Estimate(password)
	return 1
}
