package matching

import (
	"strings"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

func sequenceMatch(password string) []match.Match {
	var matches []match.Match
	passwordRunes := []rune(password)
	for i := 0; i < len(passwordRunes); {
		j := i + 1
		var seq string
		var seqName string
		seqDirection := 0
		for seqCandidateName, seqCandidate := range sequences {
			iN := strings.IndexRune(seqCandidate, passwordRunes[i])
			var jN int
			if j < len(passwordRunes) {
				jN = strings.IndexRune(seqCandidate, passwordRunes[j])
			} else {
				jN = -1
			}

			if iN > -1 && jN > -1 {
				direction := jN - iN
				if direction == 1 || direction == -1 {
					seq = seqCandidate
					seqName = seqCandidateName
					seqDirection = direction
					break
				}
			}

		}

		if seq != "" {
			for {
				var prevN, curN int
				if j < len(passwordRunes) {
					prevChar, curChar := passwordRunes[j-1], passwordRunes[j]
					prevN, curN = strings.IndexRune(seq, prevChar), strings.IndexRune(seq, curChar)
				}

				if j == len(passwordRunes) || curN < 0 || curN-prevN != seqDirection {
					if j-i > 2 {
						matchSequence := match.Match{
							Pattern:        "sequence",
							I:              i,
							J:              j - 1,
							Token:          string(passwordRunes[i:j]),
							DictionaryName: seqName,
						}

						matchSequence.Entropy = entropy.SequenceEntropy(matchSequence, len(seq), (seqDirection == 1))
						matches = append(matches, matchSequence)
					}
					break
				} else {
					j++
				}

			}
		}
		i = j
	}
	return matches
}
