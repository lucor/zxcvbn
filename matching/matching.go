package matching

import (
	"sort"
	"sync"

	"go.lucor.dev/zxcvbn/adjacency"
	"go.lucor.dev/zxcvbn/frequency"
	"go.lucor.dev/zxcvbn/match"
)

var (
	dictionaryMatchers []match.Matcher
	matchers           []match.Matcher
	adjacencyGraphs    []adjacency.Graph
	l33tTable          adjacency.Graph
	matchersOnce       sync.Once
	sequences          = map[string]string{
		"lower":  "abcdefghijklmnopqrstuvwxyz",
		"upper":  "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"digits": "0123456789",
	}
)

// Omnimatch runs all matchers against the password
func Omnimatch(password string, userInputs []string, filters ...func(match.Matcher) bool) (matches []match.Match) {
	matchersOnce.Do(loadMatchers)

	if userInputs != nil {
		userInputMatcher := buildDictMatcher("user_inputs", buildRankedDict(userInputs))
		matches = userInputMatcher(password)
	}

	for _, matcher := range matchers {
		shouldBeFiltered := false
		for i := range filters {
			if filters[i](matcher) {
				shouldBeFiltered = true
				break
			}
		}
		if !shouldBeFiltered {
			matches = append(matches, matcher.MatchingFunc(password)...)
		}
	}
	sort.Sort(match.Matches(matches))
	return matches
}

func loadMatchers() {
	for name, list := range frequency.LoadLists() {
		dictionaryMatchers = append(dictionaryMatchers, match.Matcher{
			MatchingFunc: buildDictMatcher(name, buildRankedDict(list.List)),
			ID:           name,
		})
	}

	l33tTable = adjacency.GetGraph(adjacency.LeetGraph)

	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardQwerty))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardDvorak))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardKeypad))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardMacKeypad))

	matchers = append(matchers, dictionaryMatchers...)
	matchers = append(matchers, match.Matcher{MatchingFunc: spatialMatch, ID: spatialMatcherName})
	matchers = append(matchers, match.Matcher{MatchingFunc: repeatMatch, ID: repeatMatcherName})
	matchers = append(matchers, match.Matcher{MatchingFunc: sequenceMatch, ID: sequenceMatcherName})
	matchers = append(matchers, match.Matcher{MatchingFunc: l33tMatch, ID: L33TMatcherName})
	matchers = append(matchers, match.Matcher{MatchingFunc: dateSepMatcher, ID: dateSepMatcherName})
	matchers = append(matchers, match.Matcher{MatchingFunc: dateWithoutSepMatch, ID: dateWithOutSepMatcherName})
}
