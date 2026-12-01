package matching

import (
	"regexp"
	"strconv"
	"unicode/utf8"

	"go.lucor.dev/zxcvbn/internal/entropy"
	"go.lucor.dev/zxcvbn/internal/match"
)

var (
	dateRxYearSuffix    = regexp.MustCompile(`((\d{1,2})(\s|-|\/|\\|_|\.)(\d{1,2})(\s|-|\/|\\|_|\.)(19\d{2}|20\d{2}|\d{2}))`)
	dateRxYearPrefix    = regexp.MustCompile(`((19\d{2}|20\d{2}|\d{2})(\s|-|/|\\|_|\.)(\d{1,2})(\s|-|/|\\|_|\.)(\d{1,2}))`)
	dateWithOutSepMatch = regexp.MustCompile(`\d{4,8}`)
)

// checkDate resolves a reversed day and month when their values make the order clear, then validates the calendar date.
func checkDate(day, month, year int64) (bool, int64, int64, int64) {
	if month > 12 && month <= 31 && day >= 1 && day <= 12 {
		day, month = month, day
	}
	if day < 1 || day > 31 || month < 1 || month > 12 {
		return false, 0, 0, 0
	}
	if !((1900 <= year && year <= 2099) || (0 <= year && year <= 99)) {
		return false, 0, 0, 0
	}

	daysInMonth := int64(31)
	switch month {
	case 4, 6, 9, 11:
		daysInMonth = 30
	case 2:
		daysInMonth = 28
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			daysInMonth = 29
		}
	}
	if day > daysInMonth {
		return false, 0, 0, 0
	}

	return true, day, month, year
}

// isASCIIDigitAt reports whether an in-range byte is an ASCII digit.
func isASCIIDigitAt(value string, index int) bool {
	return index >= 0 && index < len(value) && value[index] >= '0' && value[index] <= '9'
}

// dateSepMatcher converts valid separated dates into scoring matches.
func dateSepMatcher(password string) []match.Match {
	dateMatches := dateSepMatchHelper(password)

	var matches []match.Match
	for _, dateMatch := range dateMatches {
		matches = append(matches, match.Match{
			I:              dateMatch.I,
			J:              dateMatch.J,
			Entropy:        entropy.DateEntropy(dateMatch),
			DictionaryName: "date_match",
			Token:          dateMatch.Token,
		})
	}
	return matches
}

// dateSepMatchHelper extracts valid dates using the byte positions returned by the regexps.
func dateSepMatchHelper(password string) []match.DateMatch {
	var matches []match.DateMatch
	for _, indexes := range dateRxYearSuffix.FindAllStringSubmatchIndex(password, -1) {
		if isASCIIDigitAt(password, indexes[0]-1) || isASCIIDigitAt(password, indexes[1]) {
			continue
		}
		day, _ := strconv.ParseInt(password[indexes[8]:indexes[9]], 10, 16)
		month, _ := strconv.ParseInt(password[indexes[4]:indexes[5]], 10, 16)
		year, _ := strconv.ParseInt(password[indexes[12]:indexes[13]], 10, 16)
		dateMatch := match.DateMatch{
			I:         utf8.RuneCountInString(password[:indexes[0]]),
			J:         utf8.RuneCountInString(password[:indexes[1]]) - 1,
			Token:     password[indexes[0]:indexes[1]],
			Separator: password[indexes[10]:indexes[11]],
		}
		if valid, day, month, year := checkDate(day, month, year); valid {
			dateMatch.Pattern = "date"
			dateMatch.Day = day
			dateMatch.Month = month
			dateMatch.Year = year
			matches = append(matches, dateMatch)
		}
	}

	for _, indexes := range dateRxYearPrefix.FindAllStringSubmatchIndex(password, -1) {
		if isASCIIDigitAt(password, indexes[0]-1) || isASCIIDigitAt(password, indexes[1]) {
			continue
		}
		year, _ := strconv.ParseInt(password[indexes[4]:indexes[5]], 10, 16)
		day, _ := strconv.ParseInt(password[indexes[8]:indexes[9]], 10, 16)
		month, _ := strconv.ParseInt(password[indexes[12]:indexes[13]], 10, 16)
		dateMatch := match.DateMatch{
			I:         utf8.RuneCountInString(password[:indexes[0]]),
			J:         utf8.RuneCountInString(password[:indexes[1]]) - 1,
			Token:     password[indexes[0]:indexes[1]],
			Separator: password[indexes[10]:indexes[11]],
		}
		if valid, day, month, year := checkDate(day, month, year); valid {
			dateMatch.Pattern = "date"
			dateMatch.Day = day
			dateMatch.Month = month
			dateMatch.Year = year
			matches = append(matches, dateMatch)
		}
	}

	return matches
}

// dateWithoutSepMatch converts valid unseparated dates into scoring matches.
func dateWithoutSepMatch(password string) []match.Match {
	dateMatches := dateWithoutSepMatchHelper(password)

	var matches []match.Match
	for _, dateMatch := range dateMatches {
		matches = append(matches, match.Match{
			I:              dateMatch.I,
			J:              dateMatch.J,
			Entropy:        entropy.DateEntropy(dateMatch),
			DictionaryName: "date_match",
			Token:          dateMatch.Token,
		})
	}
	return matches
}

// dateWithoutSepMatchHelper tries two- and four-digit years at both ends of each digit run.
func dateWithoutSepMatchHelper(password string) []match.DateMatch {
	var matches []match.DateMatch
	for _, indexes := range dateWithOutSepMatch.FindAllStringIndex(password, -1) {
		if isASCIIDigitAt(password, indexes[0]-1) || isASCIIDigitAt(password, indexes[1]) {
			continue
		}
		token := password[indexes[0]:indexes[1]]
		start := utf8.RuneCountInString(password[:indexes[0]])
		end := utf8.RuneCountInString(password[:indexes[1]]) - 1

		for yearLength := 2; yearLength <= 4; yearLength += 2 {
			dayMonthLength := len(token) - yearLength
			if dayMonthLength < 2 || dayMonthLength > 4 {
				continue
			}

			for yearAtStart := 0; yearAtStart <= 1; yearAtStart++ {
				dayMonth := token[:dayMonthLength]
				yearText := token[dayMonthLength:]
				if yearAtStart == 1 {
					yearText = token[:yearLength]
					dayMonth = token[yearLength:]
				}
				year, err := strconv.ParseInt(yearText, 10, 16)
				if err != nil || (yearLength == 4 && (year < 1900 || year > 2099)) {
					continue
				}

				for firstLength := 1; firstLength <= 2; firstLength++ {
					secondLength := len(dayMonth) - firstLength
					if secondLength < 1 || secondLength > 2 {
						continue
					}
					first, err := strconv.ParseInt(dayMonth[:firstLength], 10, 16)
					if err != nil {
						continue
					}
					second, err := strconv.ParseInt(dayMonth[firstLength:], 10, 16)
					if err != nil {
						continue
					}
					if valid, day, month, year := checkDate(first, second, year); valid {
						matches = append(matches, match.DateMatch{
							Pattern: "date",
							I:       start,
							J:       end,
							Token:   token,
							Day:     day,
							Month:   month,
							Year:    year,
						})
					}
				}
			}
		}
	}

	return matches
}
