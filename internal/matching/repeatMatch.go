package matching

import (
	"strings"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

func repeatMatch(password string) []match.Match {
	var matches []match.Match
	passwordRunes := []rune(password)
	if len(passwordRunes) < 3 {
		return matches
	}

	currentStreak := 1
	for i := 1; i < len(passwordRunes); i++ {
		if strings.EqualFold(string(passwordRunes[i]), string(passwordRunes[i-1])) {
			currentStreak++
			continue
		}

		if currentStreak > 2 {
			iPos := i - currentStreak
			jPos := i - 1
			matchRepeat := match.Match{
				Pattern:        "repeat",
				I:              iPos,
				J:              jPos,
				Token:          string(passwordRunes[iPos : jPos+1]),
				DictionaryName: string(passwordRunes[i-1]),
			}
			matchRepeat.Entropy = entropy.RepeatEntropy(matchRepeat)
			matches = append(matches, matchRepeat)
		}

		currentStreak = 1
	}

	if currentStreak > 2 {
		iPos := len(passwordRunes) - currentStreak
		jPos := len(passwordRunes) - 1
		matchRepeat := match.Match{
			Pattern:        "repeat",
			I:              iPos,
			J:              jPos,
			Token:          string(passwordRunes[iPos : jPos+1]),
			DictionaryName: string(passwordRunes[jPos]),
		}
		matchRepeat.Entropy = entropy.RepeatEntropy(matchRepeat)
		matches = append(matches, matchRepeat)
	}
	return matches
}
