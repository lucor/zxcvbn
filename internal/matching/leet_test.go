package matching

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

func TestL33tMatch(t *testing.T) {
	initializeTestMatchers()

	tests := []struct {
		name     string
		password string
		token    string
		start    int
		end      int
	}{
		{
			name:     "ambiguous substitutions",
			password: "1||",
			token:    "ill",
			start:    0,
			end:      2,
		},
		{
			name:     "repeated substitutions",
			password: "p@$$w0rd",
			token:    "password",
			start:    0,
			end:      7,
		},
		{
			name:     "Unicode prefix",
			password: "é p@ssw0rd",
			token:    "password",
			start:    2,
			end:      9,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matches := l33tMatch(test.password)
			var found *match.Match
			for i := range matches {
				if matches[i].Token == test.token && matches[i].I == test.start && matches[i].J == test.end {
					found = &matches[i]
					break
				}
			}

			if assert.NotNil(t, found) {
				assert.Equal(t, "dictionary_3117", found.DictionaryName)
				rank := 0
				for _, entry := range rankedDictionary {
					if entry.word == strings.ToLower(test.token) {
						rank = entry.rank
						break
					}
				}
				assert.NotZero(t, rank)
				baseEntropy := entropy.DictionaryEntropy(*found, float64(rank))
				extraEntropy := entropy.ExtraLeetEntropy(*found, test.password)
				assert.Equal(t, baseEntropy+extraEntropy, found.Entropy)
				assert.Greater(t, extraEntropy, 0.0)
			}

			seen := make(map[matchInterval]bool)
			for _, result := range matches {
				interval := matchInterval{i: result.I, j: result.J}
				assert.False(t, seen[interval], "duplicate leetspeak match for interval %+v", interval)
				seen[interval] = true
			}
		})
	}
}

func TestL33tMatchKeepsLowestEntropyForInterval(t *testing.T) {
	initializeTestMatchers()
	matcher := leetMatcher{
		password:     "@a",
		token:        []rune("aa"),
		matchIndexes: make(map[matchInterval]int),
	}

	matcher.addMatch(0, 1, 2)
	matcher.addMatch(0, 1, 1)

	assert.Len(t, matcher.matches, 1)
	assert.Equal(t, entropy.DictionaryEntropy(matcher.matches[0], 1)+
		entropy.ExtraLeetEntropy(matcher.matches[0], matcher.password), matcher.matches[0].Entropy)
}

func TestL33tMatchHandlesManySubstitutions(t *testing.T) {
	initializeTestMatchers()
	password := strings.Repeat("p@$$w0rd", 32)
	matches := l33tMatch(password)

	passwordMatches := 0
	for _, match := range matches {
		if match.Token == "password" {
			passwordMatches++
		}
	}
	assert.Equal(t, 32, passwordMatches)
}

func BenchmarkL33tMatch(b *testing.B) {
	initializeTestMatchers()
	benchmarks := []struct {
		name     string
		password string
	}{
		{
			name:     "short",
			password: "p@ssw0rd",
		},
		{
			name:     "repeated_substitutions",
			password: strings.Repeat("p@$$w0rd", 32),
		},
		{
			name:     "ambiguous_substitutions",
			password: strings.Repeat("|1", 64),
		},
		{
			name:     "former_oom_case",
			password: "%6|a(+|<91%{s91![go0li0soe||",
		},
		{
			name:     "former_oom_repeated_ambiguity",
			password: strings.Repeat("|1", 9),
		},
		{
			name:     "former_oom_mixed_ambiguity",
			password: "7|1!7|1!7|1!7|1!7|1!69",
		},
		{
			name:     "former_worst_case",
			password: "4@8({[<3691!|1|70$5+7%24@8({[<36",
		},
		{
			name:     "former_worst_case_repeated",
			password: "4@8({[<3691!|1|70$5+7%24@8({[<364@8({[<3691!|1|70$5+7%24@8({[<364@8({[<3691!|1|70$5+7%24@8({[<36",
		},
		{
			name:     "former_high_branch_case",
			password: "m&u]z^ou;\\!0o7t*x}uo)[s%kb618h#'gks|z\\!l3%8:z>pcq=!5w%\"%gs~@]5as`g&.'\\z4/\\`.nz$>yck.!%twu{})|%x8)$6\"",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				l33tMatch(benchmark.password)
			}
		})
	}
}
