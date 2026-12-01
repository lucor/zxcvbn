package matching

import (
	"strings"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

func dictionaryMatch(password string) []match.Match {
	var results []match.Match
	passwordRunes := []rune(password)
	pwLowerRunes := []rune(strings.ToLower(password))
	length := len(pwLowerRunes)

	for i := 0; i < length; i++ {
		for j := i; j < length; j++ {
			word := pwLowerRunes[i : j+1]
			if val, ok := rankedDictionary[string(word)]; ok {
				matchDic := match.Match{Pattern: "dictionary",
					DictionaryName: "dictionary",
					I:              i,
					J:              j,
					Token:          string(passwordRunes[i : j+1]),
				}
				matchDic.Entropy = entropy.DictionaryEntropy(matchDic, float64(val))

				results = append(results, matchDic)
			}
		}
	}

	return results
}
