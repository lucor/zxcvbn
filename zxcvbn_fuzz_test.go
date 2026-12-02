package zxcvbn

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzEstimate(f *testing.F) {
	f.Add([]byte("password"))
	f.Add([]byte("p@ssw0rd"))
	f.Add([]byte("1990-1-1"))
	f.Add([]byte(""))
	f.Add([]byte{0xff})
	f.Add([]byte(strings.Repeat("a", maxPasswordCodePoints)))
	f.Add([]byte(strings.Repeat("a", maxPasswordCodePoints+1)))

	f.Fuzz(func(t *testing.T, data []byte) {
		password := string(data)
		score, err := Estimate(password)
		if !utf8.Valid(data) {
			if err == nil {
				t.Fatal("Estimate accepted invalid UTF-8")
			}
			return
		}

		if utf8.RuneCount(data) > maxPasswordCodePoints {
			if err == nil {
				t.Fatal("Estimate accepted a password over the code point limit")
			}
			return
		}
		if err != nil {
			t.Fatalf("Estimate rejected valid input: %v", err)
		}
		if score < 0 || score > 4 {
			t.Fatalf("Estimate returned out-of-range score %d", score)
		}
	})
}
