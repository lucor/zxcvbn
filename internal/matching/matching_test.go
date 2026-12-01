package matching

import (
	"runtime"
	"strconv"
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
		assert.Equal(t, 8, matches[0].J)
		assert.Equal(t, "1/1/1990", matches[0].Token)
	})

	t.Run("date without separator after Unicode prefix", func(t *testing.T) {
		matches := dateWithoutSepMatchHelper("é01011990")
		assert.NotEmpty(t, matches)
		for _, match := range matches {
			assert.Equal(t, 1, match.I)
			assert.Equal(t, 8, match.J)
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
			entropy:  18.183,
			score:    0,
		},
		{
			name:     "date without separator",
			password: "01011990",
			matcher:  dateWithoutSepMatch,
			entropy:  16.183,
			score:    0,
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

func TestDateMatchesWithSeparators(t *testing.T) {
	for _, test := range []struct {
		name     string
		password string
		count    int
	}{
		{name: "at password end", password: "prefix 1/1/1990", count: 1},
		{name: "repeated dates", password: "1/1/1990 x 1/1/1990", count: 2},
		{name: "year first", password: "1990-1-1", count: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			matches := dateSepMatchHelper(test.password)
			assert.Len(t, matches, test.count)
			for _, dateMatch := range matches {
				assert.Equal(t, test.password[dateMatch.I:dateMatch.J+1], dateMatch.Token)
			}
		})
	}

	dateMatches := dateSepMatchHelper("12/1/1990")
	assert.Len(t, dateMatches, 1)
	dateMatch := dateMatches[0]
	assert.Equal(t, int64(1), dateMatch.Day)
	assert.Equal(t, int64(12), dateMatch.Month)
}

func TestRepeatedDateMatchesUseTheirOwnPositions(t *testing.T) {
	separated := dateSepMatchHelper("1/1/1990 x 1/1/1990")
	assert.Len(t, separated, 2)
	assert.Equal(t, 0, separated[0].I)
	assert.Equal(t, 7, separated[0].J)
	assert.Equal(t, 11, separated[1].I)
	assert.Equal(t, 18, separated[1].J)

	unseparated := dateWithoutSepMatchHelper("01011990x01011990")
	assert.Len(t, unseparated, 2)
	assert.Equal(t, 0, unseparated[0].I)
	assert.Equal(t, 7, unseparated[0].J)
	assert.Equal(t, 9, unseparated[1].I)
	assert.Equal(t, 16, unseparated[1].J)
}

func TestDateMatchesAfterUnicodePrefix(t *testing.T) {
	separated := dateSepMatchHelper("é1/1/1990")
	assert.Len(t, separated, 1)
	assert.Equal(t, 1, separated[0].I)
	assert.Equal(t, 8, separated[0].J)
	assert.Equal(t, "1/1/1990", separated[0].Token)

	unseparated := dateWithoutSepMatchHelper("é01011990")
	assert.Len(t, unseparated, 1)
	assert.Equal(t, 1, unseparated[0].I)
	assert.Equal(t, 8, unseparated[0].J)
	assert.Equal(t, "01011990", unseparated[0].Token)
}

func TestInvalidDatesAreRejected(t *testing.T) {
	for _, password := range []string{
		"0/1/1990",
		"1/0/1990",
		"31/4/1990",
		"29/2/1900",
		"32/1/1990",
		"1/1/1899",
		"00011990",
		"31041990",
		"29021900",
	} {
		t.Run(password, func(t *testing.T) {
			assert.Empty(t, dateSepMatchHelper(password))
		})
	}
	for _, password := range []string{"00011990", "31041990", "29021900", "13311990", "01010001", "01011899"} {
		t.Run(password, func(t *testing.T) {
			assert.Empty(t, dateWithoutSepMatchHelper(password))
		})
	}
	assert.Empty(t, dateWithoutSepMatchHelper("123456789"))

	assert.Len(t, dateSepMatchHelper("29/2/2000"), 1)
	var foundLeapYear bool
	for _, dateMatch := range dateWithoutSepMatchHelper("29022000") {
		if dateMatch.Year == 2000 {
			foundLeapYear = true
		}
	}
	assert.True(t, foundLeapYear)
}

func TestSeparatedDatesRequireDigitBoundaries(t *testing.T) {
	for _, password := range []string{"1899/1/1", "123/1/1990"} {
		t.Run(password, func(t *testing.T) {
			assert.Empty(t, dateSepMatchHelper(password))
		})
	}
}

func TestFourDigitDateYearBounds(t *testing.T) {
	for _, test := range []struct {
		year  int64
		valid bool
	}{
		{year: 1899},
		{year: 1900, valid: true},
		{year: 2020, valid: true},
		{year: 2099, valid: true},
		{year: 2100},
	} {
		t.Run(strconv.FormatInt(test.year, 10), func(t *testing.T) {
			separatedPrefix := dateSepMatchHelper(strconv.FormatInt(test.year, 10) + "/1/1")
			separatedSuffix := dateSepMatchHelper("1/1/" + strconv.FormatInt(test.year, 10))
			unseparatedPrefix := dateWithoutSepMatchHelper(strconv.FormatInt(test.year, 10) + "0101")
			unseparatedSuffix := dateWithoutSepMatchHelper("0101" + strconv.FormatInt(test.year, 10))

			assert.Equal(t, test.valid, containsDateYear(separatedPrefix, test.year))
			assert.Equal(t, test.valid, containsDateYear(separatedSuffix, test.year))
			assert.Equal(t, test.valid, containsDateYear(unseparatedPrefix, test.year))
			assert.Equal(t, test.valid, containsDateYear(unseparatedSuffix, test.year))
		})
	}
}

func containsDateYear(matches []match.DateMatch, year int64) bool {
	for _, dateMatch := range matches {
		if dateMatch.Year == year {
			return true
		}
	}
	return false
}

func TestDateWithoutSeparatorsMatchRepeatedAndSixDigitDates(t *testing.T) {
	matches := dateWithoutSepMatchHelper("010190x010190")
	assert.Len(t, matches, 2)
	assert.Equal(t, 0, matches[0].I)
	assert.Equal(t, 5, matches[0].J)
	assert.Equal(t, "010190", matches[0].Token)
	assert.Equal(t, 7, matches[1].I)
	assert.Equal(t, 12, matches[1].J)
	assert.Equal(t, "010190", matches[1].Token)
}

func TestDateWithoutSepMatch(t *testing.T) {
	matches := dateWithoutSepMatch("11091991")
	assert.Len(t, matches, 1, "Lenght should be 1")

	matches = dateWithoutSepMatch("20010911")
	assert.Len(t, matches, 1, "Lenght should be 1")
}
