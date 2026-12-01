package matching

import (
	"log"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.lucor.dev/zxcvbn/internal/frequency"
	"go.lucor.dev/zxcvbn/internal/match"
	"go.lucor.dev/zxcvbn/internal/scoring"
)

func initializeTestMatchers() {
	matchersOnce.Do(loadMatchers)
}

//DateSepMatch("1991-09-11jibjab11.9.1991")
//[{date 16 25  . 9 11 1991} {date 0 10  - 9 11 1991}]

// TODO think about how to write this test. . .
//
//	func TestDateSepMatch(t *testing.T) {
//		matches := dateSepMatchHelper("1991-09-11jibjab11.9.1991")
//
//		assert.Len(t, matches, 2, "Length should be 2")
//
//		for _, match := range matches {
//			if match.Separator == "." {
//				assert.Equal(t, 16, match.I)
//				assert.Equal(t, 25, match.J)
//				assert.Equal(t, int64(9), match.Day)
//				assert.Equal(t, int64(11), match.Month)
//				assert.Equal(t, int64(1991), match.Year)
//			} else {
//				assert.Equal(t, 0, match.I)
//				assert.Equal(t, 10, match.J)
//				assert.Equal(t, int64(9), match.Day)
//				assert.Equal(t, int64(11), match.Month)
//				assert.Equal(t, int64(1991), match.Year)
//			}
//		}
//
// }
func TestRepeatMatch(t *testing.T) {
	//aaaBbBb
	matches := repeatMatch("aaabBbB")

	assert.Len(t, matches, 2, "Lenght should be 2")

	for _, match := range matches {
		if strings.ToLower(match.DictionaryName) == "b" {
			assert.Equal(t, 3, match.I)
			assert.Equal(t, 6, match.J)
			assert.Equal(t, "bBbB", match.Token)
			assert.NotZero(t, match.Entropy, "Entropy should be set")
		} else {
			assert.Equal(t, 0, match.I)
			assert.Equal(t, 2, match.J)
			assert.Equal(t, "aaa", match.Token)
			assert.NotZero(t, match.Entropy, "Entropy should be set")

		}
	}
}

func TestUnicodeMatcherBoundaries(t *testing.T) {
	initializeTestMatchers()

	t.Run("dictionary token preserves original text and code point bounds", func(t *testing.T) {
		matches := dictionaryMatch("ÉPassword")
		found := false
		for _, match := range matches {
			if match.Token == "Password" {
				assert.Equal(t, 1, match.I)
				assert.Equal(t, 8, match.J)
				found = true
				break
			}
		}
		assert.True(t, found, "dictionary match for Password not found")

		matches = dictionaryMatch("e\u0301Password")
		found = false
		for _, match := range matches {
			if match.Token == "Password" {
				assert.Equal(t, 2, match.I)
				assert.Equal(t, 9, match.J)
				found = true
				break
			}
		}
		assert.True(t, found, "dictionary match after combining accent not found")
	})

	t.Run("repeated accented characters", func(t *testing.T) {
		matches := repeatMatch("éööööx")
		assert.Len(t, matches, 1)
		assert.Equal(t, 1, matches[0].I)
		assert.Equal(t, 4, matches[0].J)
		assert.Equal(t, "öööö", matches[0].Token)
		assert.Equal(t, 6.700439718141092, matches[0].Entropy)
	})

	t.Run("sequence after Unicode prefix", func(t *testing.T) {
		matches := sequenceMatch("éabcd")
		assert.Len(t, matches, 1)
		assert.Equal(t, 1, matches[0].I)
		assert.Equal(t, 4, matches[0].J)
		assert.Equal(t, "abcd", matches[0].Token)
	})

	t.Run("keyboard pattern after Unicode prefix", func(t *testing.T) {
		matches := spatialMatch("éqwerty")
		assert.Len(t, matches, 1)
		assert.Equal(t, 1, matches[0].I)
		assert.Equal(t, 6, matches[0].J)
		assert.Equal(t, "qwerty", matches[0].Token)
	})

	t.Run("date boundaries after Unicode prefix", func(t *testing.T) {
		matches := dateSepMatchHelper("é1/1/1990")
		assert.Len(t, matches, 1)
		assert.Equal(t, 1, matches[0].I)
		assert.Equal(t, 9, matches[0].J)
		assert.Equal(t, "1/1/1990", matches[0].Token)
	})

	t.Run("date without separator after Unicode prefix", func(t *testing.T) {
		matches := dateWithoutSepMatchHelper("é01011990")
		assert.NotEmpty(t, matches)
		for _, match := range matches {
			assert.Equal(t, 1, match.I)
			assert.Equal(t, 9, match.J)
		}
	})

	t.Run("leetspeak after Unicode prefix", func(t *testing.T) {
		matches := l33tMatch("é p@ssw0rd")
		found := false
		for _, match := range matches {
			if match.Token == "password" && match.I == 2 && match.J == 9 {
				found = true
				break
			}
		}
		assert.True(t, found, "leetspeak match should use code point bounds")
	})
}

func TestSequenceMatch(t *testing.T) {
	//abcdjibjacLMNOPjibjac1234  => abcd LMNOP 1234

	matches := sequenceMatch("abcdjibjacLMNOPjibjac1234")
	assert.Len(t, matches, 3, "Lenght should be 3")

	for _, match := range matches {
		if match.DictionaryName == "lower" {
			assert.Equal(t, 0, match.I)
			assert.Equal(t, 3, match.J)
			assert.Equal(t, "abcd", match.Token)
			assert.NotZero(t, match.Entropy, "Entropy should be set")
		} else if match.DictionaryName == "upper" {
			assert.Equal(t, 10, match.I)
			assert.Equal(t, 14, match.J)
			assert.Equal(t, "LMNOP", match.Token)
			assert.NotZero(t, match.Entropy, "Entropy should be set")
		} else if match.DictionaryName == "digits" {
			assert.Equal(t, 21, match.I)
			assert.Equal(t, 24, match.J)
			assert.Equal(t, "1234", match.Token)
			assert.NotZero(t, match.Entropy, "Entropy should be set")
		} else {
			assert.True(t, false, "Unknow dictionary")
		}
	}
}

func TestSequenceStopsAtNonAlphabetRune(t *testing.T) {
	for _, password := range []string{"cba!", "cbaé", "cba漢"} {
		t.Run(password, func(t *testing.T) {
			matches := sequenceMatch(password)
			assert.Len(t, matches, 1)
			assert.Equal(t, 0, matches[0].I)
			assert.Equal(t, 2, matches[0].J)
			assert.Equal(t, "cba", matches[0].Token)
		})
	}
}

func TestSpatialMatchQwerty(t *testing.T) {
	initializeTestMatchers()
	matches := spatialMatch("qwerty")
	assert.Len(t, matches, 1, "Lenght should be 1")
	assert.NotZero(t, matches[0].Entropy, "Entropy should be set")

	matches = spatialMatch("asdf")
	assert.Len(t, matches, 1, "Lenght should be 1")
	assert.NotZero(t, matches[0].Entropy, "Entropy should be set")

}

func TestSpatialMatchDvorak(t *testing.T) {
	initializeTestMatchers()
	matches := spatialMatch("aoeuidhtns")
	assert.Len(t, matches, 1, "Lenght should be 1")
	assert.NotZero(t, matches[0].Entropy, "Entropy should be set")

}

func TestDictionaryMatch(t *testing.T) {
	initializeTestMatchers()
	matches := dictionaryMatch("first")
	assert.NotEmpty(t, matches)
	for _, match := range matches {
		assert.NotZero(t, match.Entropy, "Entropy should be set")

	}
}

func TestRankedDictionaryKeepsLowestRank(t *testing.T) {
	rankedDictionary := buildRankedDictionary(map[string]frequency.List{
		"first": {
			Name: "first",
			List: []string{"shared", "first-only"},
		},
		"second": {
			Name: "second",
			List: []string{"other", "shared"},
		},
	})

	assert.Equal(t, []dictionaryEntry{
		{word: "first-only", rank: 2},
		{word: "other", rank: 1},
		{word: "shared", rank: 1},
	}, rankedDictionary)
}

var dictionaryBuildSink struct {
	ranked []dictionaryEntry
}

func BenchmarkDictionaryIndexInitialization(b *testing.B) {
	lists, err := frequency.LoadLists()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ranked := buildRankedDictionary(lists)
		dictionaryBuildSink.ranked = ranked
	}
	b.StopTimer()

	dictionaryBuildSink = struct{ ranked []dictionaryEntry }{}
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.KeepAlive(lists)
	ranked := buildRankedDictionary(lists)
	dictionaryBuildSink.ranked = ranked
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(lists)
	b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)), "retained-B")
}

func TestEntropyAndScoreRegression(t *testing.T) {
	initializeTestMatchers()
	tests := []struct {
		name     string
		password string
		matcher  func(string) []match.Match
		entropy  float64
		score    int
	}{
		{
			name:     "dictionary",
			password: "password",
			matcher:  dictionaryMatch,
			entropy:  0,
			score:    0,
		},
		{
			name:     "spatial",
			password: "qwerty",
			matcher:  spatialMatch,
			entropy:  12.424,
			score:    0,
		},
		{
			name:     "repeat",
			password: "aaaa",
			matcher:  repeatMatch,
			entropy:  6.7,
			score:    0,
		},
		{
			name:     "sequence",
			password: "abcdef",
			matcher:  sequenceMatch,
			entropy:  2.585,
			score:    0,
		},
		{
			name:     "leet",
			password: "p@ssw0rd",
			matcher:  l33tMatch,
			entropy:  6.539,
			score:    0,
		},
		{
			name:     "date separator",
			password: "1/1/1990",
			matcher:  dateSepMatcher,
			entropy:  43.41,
			score:    4,
		},
		{
			name:     "date without separator",
			password: "01011990",
			matcher:  dateWithoutSepMatch,
			entropy:  26.575,
			score:    1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotEntropy, gotScore := scoring.Estimate(test.password, test.matcher(test.password))
			assert.Equal(t, test.entropy, gotEntropy)
			assert.Equal(t, test.score, gotScore)
		})
	}
}

func TestDateWithoutSepMatch(t *testing.T) {
	matches := dateWithoutSepMatch("11091991")
	assert.Len(t, matches, 1, "Lenght should be 1")

	matches = dateWithoutSepMatch("20010911")
	assert.Len(t, matches, 1, "Lenght should be 1")
	log.Println(matches)

	//matches := dateWithoutSepMatch("110991")
	//assert.Len(t, matches, 21, "Lenght should be blarg")
}
