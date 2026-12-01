package matching

import (
	"sort"
	"unicode"
	"unicode/utf8"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

type matchInterval struct {
	i int
	j int
}

type dictionaryRange struct {
	start int
	end   int
}

type leetMatcher struct {
	password      string
	passwordRunes []rune
	substitutions map[rune][]rune
	assignments   map[rune]rune
	token         []rune
	matches       []match.Match
	matchIndexes  map[matchInterval]int
}

// l33tMatch finds dictionary words that match the password with leetspeak substitutions.
func l33tMatch(password string) []match.Match {
	passwordRunes := []rune(password)
	hasSubstitution := false
	for _, char := range passwordRunes {
		if len(leetSubstitutions[char]) > 0 {
			hasSubstitution = true
			break
		}
	}
	if !hasSubstitution {
		return nil
	}

	matcher := leetMatcher{
		password:      password,
		passwordRunes: passwordRunes,
		substitutions: leetSubstitutions,
		assignments:   make(map[rune]rune),
		matchIndexes:  make(map[matchInterval]int),
	}
	for start := range passwordRunes {
		clear(matcher.assignments)
		matcher.token = matcher.token[:0]
		matcher.walk(start, start, 0, dictionaryRange{end: len(rankedDictionary)}, false)
	}

	return matcher.matches
}

// buildLeetSubstitutions reverses the leetspeak table for quick character lookup.
func buildLeetSubstitutions(graph map[string][]string) map[rune][]rune {
	keys := make([]string, 0, len(graph))
	for key := range graph {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	substitutions := make(map[rune][]rune)
	for _, key := range keys {
		keyRunes := []rune(key)
		if len(keyRunes) != 1 {
			continue
		}
		for _, encoded := range graph[key] {
			encodedRunes := []rune(encoded)
			if len(encodedRunes) == 1 {
				substitutions[encodedRunes[0]] = append(substitutions[encodedRunes[0]], keyRunes[0])
			}
		}
	}
	return substitutions
}

// walk follows dictionary branches that match the current character or its substitutions.
// It keeps one consistent letter choice for each substituted character while exploring a word.
func (matcher *leetMatcher) walk(start, position, byteDepth int, candidates dictionaryRange, usedSubstitution bool) {
	if candidates.start < candidates.end && byteDepth > 0 {
		entry := rankedDictionary[candidates.start]
		if len(entry.word) == byteDepth && usedSubstitution {
			matcher.addMatch(start, position-1, entry.rank)
		}
	}
	if position == len(matcher.passwordRunes) {
		return
	}

	char := matcher.passwordRunes[position]
	// First try the character as written, then try each allowed leetspeak replacement.
	lowerChar := unicode.ToLower(char)
	if next := narrowDictionaryRange(rankedDictionary, candidates, byteDepth, lowerChar); next.start < next.end {
		matcher.token = append(matcher.token, char)
		matcher.walk(start, position+1, byteDepth+utf8.RuneLen(lowerChar), next, usedSubstitution)
		matcher.token = matcher.token[:len(matcher.token)-1]
	}

	for _, replacement := range matcher.substitutions[char] {
		assigned, hasAssignment := matcher.assignments[char]
		if hasAssignment && assigned != replacement {
			continue
		}

		next := narrowDictionaryRange(rankedDictionary, candidates, byteDepth, replacement)
		if next.start == next.end {
			continue
		}
		if !hasAssignment {
			matcher.assignments[char] = replacement
		}

		matcher.token = append(matcher.token, replacement)
		matcher.walk(start, position+1, byteDepth+utf8.RuneLen(replacement), next, true)
		matcher.token = matcher.token[:len(matcher.token)-1]

		if !hasAssignment {
			delete(matcher.assignments, char)
		}
	}
}

// narrowDictionaryRange keeps only words with the requested rune at this prefix position.
func narrowDictionaryRange(entries []dictionaryEntry, candidates dictionaryRange, byteDepth int, char rune) dictionaryRange {
	start := candidates.start
	if start < candidates.end && len(entries[start].word) <= byteDepth {
		start++
	}
	end := candidates.end
	first := start + sort.Search(end-start, func(offset int) bool {
		candidate, _ := utf8.DecodeRuneInString(entries[start+offset].word[byteDepth:])
		return candidate >= char
	})
	last := first + sort.Search(end-first, func(offset int) bool {
		candidate, _ := utf8.DecodeRuneInString(entries[first+offset].word[byteDepth:])
		return candidate > char
	})
	return dictionaryRange{start: first, end: last}
}

// addMatch records a dictionary match and keeps the lower-entropy match for its interval.
func (matcher *leetMatcher) addMatch(start, end, rank int) {
	candidate := match.Match{
		Pattern:        "dictionary",
		I:              start,
		J:              end,
		Token:          string(matcher.token),
		DictionaryName: "dictionary_3117",
	}
	candidate.Entropy = entropy.DictionaryEntropy(candidate, float64(rank))
	candidate.Entropy += entropy.ExtraLeetEntropy(candidate, matcher.password)

	interval := matchInterval{i: start, j: end}
	if index, ok := matcher.matchIndexes[interval]; ok {
		if candidate.Entropy < matcher.matches[index].Entropy {
			matcher.matches[index] = candidate
		}
		return
	}

	matcher.matchIndexes[interval] = len(matcher.matches)
	matcher.matches = append(matcher.matches, candidate)
}
