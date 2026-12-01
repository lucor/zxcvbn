package scoring

import (
	"math"
	"unicode/utf8"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
	zxcvbnmath "go.lucor.dev/zxcvbn/internal/utils/math"
)

const (
	singleGuess     float64 = 0.010
	numAttackers    float64 = 100
	secondsPerGuess float64 = singleGuess / numAttackers
)

// Estimate returns the rounded entropy and score for a password.
func Estimate(password string, matches []match.Match) (float64, int) {
	bruteforceCardinality := float64(entropy.CalcBruteForceCardinality(password))
	passwordLength := utf8.RuneCountInString(password)
	upToK := make([]float64, passwordLength)

	for k := 0; k < passwordLength; k++ {
		upToK[k] = get(upToK, k-1) + math.Log2(bruteforceCardinality)

		for _, candidate := range matches {
			if candidate.J != k {
				continue
			}

			upTo := get(upToK, candidate.I-1)
			candidateEntropy := upTo + candidate.Entropy
			if candidateEntropy < upToK[candidate.J] {
				upToK[candidate.J] = candidateEntropy
			}
		}
	}

	var minEntropy float64
	if passwordLength > 0 {
		minEntropy = upToK[passwordLength-1]
	}
	crackTime := roundToXDigits(entropyToCrackTime(minEntropy), 3)
	return roundToXDigits(minEntropy, 3), crackTimeToScore(crackTime)
}

func get(values []float64, index int) float64 {
	if index < 0 || index >= len(values) {
		return 0
	}
	return values[index]
}

func entropyToCrackTime(entropy float64) float64 {
	return (0.5 * math.Pow(2, entropy)) * secondsPerGuess
}

func roundToXDigits(number float64, digits int) float64 {
	return zxcvbnmath.Round(number, .5, digits)
}

func crackTimeToScore(seconds float64) int {
	if seconds < math.Pow(10, 2) {
		return 0
	} else if seconds < math.Pow(10, 4) {
		return 1
	} else if seconds < math.Pow(10, 6) {
		return 2
	} else if seconds < math.Pow(10, 8) {
		return 3
	}

	return 4
}
