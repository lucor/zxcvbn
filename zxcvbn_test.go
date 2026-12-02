package zxcvbn

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.lucor.dev/zxcvbn/internal/matching"
	"go.lucor.dev/zxcvbn/internal/scoring"
)

func TestEstimate(t *testing.T) {
	tests := []struct {
		password string
		entropy  float64
		score    int
	}{
		{
			password: "password",
			entropy:  0,
			score:    0,
		},
		{
			password: "zxcvbn",
			entropy:  6.845,
			score:    0,
		},
		{
			password: "Tr0ub4dour&3",
			entropy:  35.895,
			score:    3,
		},
		{
			password: "qwER43@!",
			entropy:  23.997,
			score:    1,
		},
		{
			password: "correcthorsebatterystaple",
			entropy:  45.212,
			score:    4,
		},
		{
			password: "coRrecth0rseba++ery9.23.2007staple$",
			entropy:  78.04,
			score:    4,
		},
		{
			password: "D0g..................",
			entropy:  22.485,
			score:    1,
		},
		{
			password: "abcdefghijk987654321",
			entropy:  10.951,
			score:    0,
		},
		{
			password: "neverforget",
			entropy:  15.194,
			score:    0,
		},
		{
			password: "13/3/1997",
			entropy:  18.183,
			score:    0,
		},
		{
			password: "neverforget13/3/1997",
			entropy:  33.377,
			score:    2,
		},
		{
			password: "1qaz2wsx3edc",
			entropy:  20.416,
			score:    0,
		},
		{
			password: "temppass22",
			entropy:  22.179,
			score:    1,
		},
		{
			password: "briansmith",
			entropy:  4.322,
			score:    0,
		},
		{
			password: "briansmith4mayor",
			entropy:  18.64,
			score:    0,
		},
		{
			password: "password1",
			entropy:  2,
			score:    0,
		},
		{
			password: "viking",
			entropy:  7.531,
			score:    0,
		},
		{
			password: "thx1138",
			entropy:  7.426,
			score:    0,
		},
		{
			password: "ScoRpi0ns",
			entropy:  24.597,
			score:    1,
		},
		{
			password: "do you know",
			entropy:  20.257,
			score:    0,
		},
		{
			password: "ryanhunter2000",
			entropy:  14.506,
			score:    0,
		},
		{
			password: "rianhunter2000",
			entropy:  21.734,
			score:    1,
		},
		{
			password: "asdfghju7654rewq",
			entropy:  24.354,
			score:    1,
		},
		{
			password: "AOEUIDHG&*()LS_",
			entropy:  27.775,
			score:    2,
		},
		{
			password: "12345678",
			entropy:  1.585,
			score:    0,
		},
		{
			password: "defghi6789",
			entropy:  12.607,
			score:    0,
		},
		{
			password: "rosebud",
			entropy:  7.937,
			score:    0,
		},
		{
			password: "Rosebud",
			entropy:  8.937,
			score:    0,
		},
		{
			password: "ROSEBUD",
			entropy:  8.937,
			score:    0,
		},
		{
			password: "rosebuD",
			entropy:  10.937,
			score:    0,
		},
		{
			password: "ros3bud99",
			entropy:  23.134,
			score:    1,
		},
		{
			password: "r0s3bud99",
			entropy:  24.276,
			score:    1,
		},
		{
			password: "R0$38uD99",
			entropy:  32.564,
			score:    2,
		},
		{
			password: "verlineVANDERMARK",
			entropy:  26.293,
			score:    1,
		},
		{
			password: "eheuczkqyq",
			entropy:  42.813,
			score:    4,
		},
		{
			password: "rWibMFACxAUGZmxhVncy",
			entropy:  104.551,
			score:    4,
		},
		{
			password: "Ba9ZyWABu99[BK#6MBgbH88Tofv)vs$",
			entropy:  163.851,
			score:    4,
		},
	}

	for _, test := range tests {
		t.Run(test.password, func(t *testing.T) {
			matches, err := matching.Omnimatch(test.password)
			assert.NoError(t, err)

			entropy, score := scoring.Estimate(test.password, matches)
			assert.Equal(t, test.entropy, entropy)
			assert.Equal(t, test.score, score)

			gotScore, err := Estimate(test.password)
			assert.NoError(t, err)
			assert.Equal(t, test.score, gotScore)
		})
	}
}

func BenchmarkEstimate(b *testing.B) {
	passwords := []string{
		"Tr0ub4dour&3",
		"p@ssw0rdp@ssw0rdp@ssw0rd",
		"a long passphrase with several words and 1234",
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Estimate(passwords[i%len(passwords)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEstimateWorstCases(b *testing.B) {
	passwords := []struct {
		name     string
		password string
	}{
		{
			name:     "maximum_length",
			password: strings.Repeat("x", maxPasswordCodePoints),
		},
		{
			name:     "maximum_length_repeated_dictionary_prefix",
			password: strings.Repeat("a", maxPasswordCodePoints),
		},
		{
			name:     "maximum_length_ambiguous_leetspeak",
			password: strings.Repeat("|1", maxPasswordCodePoints/2),
		},
	}
	for _, test := range passwords {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := Estimate(test.password); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestEstimateUnicode(t *testing.T) {
	tests := []struct {
		name     string
		password string
		entropy  float64
		score    int
	}{
		{
			name:     "repeated accented character",
			password: "öööö",
			entropy:  6.7,
			score:    0,
		},
		{
			name:     "repeated accented character after prefix",
			password: "éöööö",
			entropy:  11.401,
			score:    0,
		},
		{
			name:     "dictionary match after Unicode case conversion",
			password: "ÉPassword",
			entropy:  6.7,
			score:    0,
		},
		{
			name:     "non-Latin script",
			password: "漢字",
			entropy:  10.089,
			score:    0,
		},
		{
			name:     "emoji",
			password: "🙂",
			entropy:  5.044,
			score:    0,
		},
		{
			name:     "repeated emoji",
			password: "🙂🙂🙂",
			entropy:  6.629,
			score:    0,
		},
		{
			name:     "mixed ASCII and Unicode",
			password: "é🧡~漢",
			entropy:  23.531,
			score:    1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matches, err := matching.Omnimatch(test.password)
			assert.NoError(t, err)

			entropy, score := scoring.Estimate(test.password, matches)
			assert.Equal(t, test.entropy, entropy)
			assert.Equal(t, test.score, score)

			gotScore, err := Estimate(test.password)
			assert.NoError(t, err)
			assert.Equal(t, test.score, gotScore)
		})
	}
}
