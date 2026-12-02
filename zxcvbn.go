// Package zxcvbn estimates password strength for Paw.
package zxcvbn

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"go.lucor.dev/zxcvbn/internal/matching"
	"go.lucor.dev/zxcvbn/internal/scoring"
)

const maxPasswordCodePoints = 256

var (
	errInvalidUTF8     = errors.New("password must be valid UTF-8")
	errPasswordTooLong = errors.New("password exceeds 256 Unicode code points")
)

// Estimate returns a password strength score from 0 to 4.
// It rejects invalid UTF-8 input and passwords over 256 Unicode code points.
func Estimate(password string) (int, error) {
	if len(password) > maxPasswordCodePoints*utf8.UTFMax {
		return 0, errPasswordTooLong
	}
	if !utf8.ValidString(password) {
		return 0, errInvalidUTF8
	}
	if password == "" {
		return 0, nil
	}

	codePoints := 0
	for range password {
		codePoints++
		if codePoints > maxPasswordCodePoints {
			return 0, errPasswordTooLong
		}
	}

	matches, err := matching.Omnimatch(password)
	if err != nil {
		return 0, fmt.Errorf("match password: %w", err)
	}
	_, score := scoring.Estimate(password, matches)
	return score, nil
}
