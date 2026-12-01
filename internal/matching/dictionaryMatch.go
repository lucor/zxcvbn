package matching

import (
	"strings"
	"unicode/utf8"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

func dictionaryMatch(password string) []match.Match {
	var results []match.Match
	passwordRunes := []rune(password)
	pwLowerRunes := []rune(strings.ToLower(password))
	length := len(pwLowerRunes)

	for i := 0; i < length; i++ {
		candidates := dictionaryRange{end: len(rankedDictionary)}
		byteDepth := 0
		for j := i; j < length; j++ {
			char := pwLowerRunes[j]
			candidates = narrowDictionaryRange(rankedDictionary, candidates, byteDepth, char)
			if candidates.start == candidates.end {
				break
			}
			byteDepth += utf8.RuneLen(char)

			entry := rankedDictionary[candidates.start]
			if len(entry.word) == byteDepth {
				matchDic := match.Match{Pattern: "dictionary",
					DictionaryName: "dictionary",
					I:              i,
					J:              j,
					Token:          string(passwordRunes[i : j+1]),
				}
				matchDic.Entropy = entropy.DictionaryEntropy(matchDic, float64(entry.rank))

				results = append(results, matchDic)
			}
		}
	}

	return results
}
