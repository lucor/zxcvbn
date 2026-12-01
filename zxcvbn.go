// Package zxcvbn estimates password strength for Paw.
package zxcvbn

import (
	"fmt"

	"go.lucor.dev/zxcvbn/internal/matching"
	"go.lucor.dev/zxcvbn/internal/scoring"
)

// Estimate returns a password strength score from 0 to 4.
func Estimate(password string) (int, error) {
	matches, err := matching.Omnimatch(password)
	if err != nil {
		return 0, fmt.Errorf("match password: %w", err)
	}
	_, score := scoring.Estimate(password, matches)
	return score, nil
}
