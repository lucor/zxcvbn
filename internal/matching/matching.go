package matching

import (
	"strings"
	"sync"

	"go.lucor.dev/zxcvbn/internal/adjacency"
	"go.lucor.dev/zxcvbn/internal/frequency"
	"go.lucor.dev/zxcvbn/internal/match"
)

var (
	rankedDictionary map[string]int
	matchers         []func(string) []match.Match
	adjacencyGraphs  []adjacency.Graph
	l33tTable        adjacency.Graph
	matchersOnce     sync.Once
	matchersErr      error
	sequences        = map[string]string{
		"lower":  "abcdefghijklmnopqrstuvwxyz",
		"upper":  "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"digits": "0123456789",
	}
)

// Omnimatch runs all matchers against the password.
func Omnimatch(password string) ([]match.Match, error) {
	matchersOnce.Do(loadMatchers)
	if matchersErr != nil {
		return nil, matchersErr
	}

	var matches []match.Match
	for _, matcher := range matchers {
		matches = append(matches, matcher(password)...)
	}
	return matches, nil
}

func loadMatchers() {
	lists, err := frequency.LoadLists()
	if err != nil {
		matchersErr = err
		return
	}

	rankedDictionary = buildRankedDictionary(lists)

	l33tTable = adjacency.GetGraph(adjacency.LeetGraph)

	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardQwerty))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardDvorak))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardKeypad))
	adjacencyGraphs = append(adjacencyGraphs, adjacency.GetGraph(adjacency.KeyboardMacKeypad))

	matchers = []func(string) []match.Match{
		dictionaryMatch,
		spatialMatch,
		repeatMatch,
		sequenceMatch,
		l33tMatch,
		dateSepMatcher,
		dateWithoutSepMatch,
	}
}

func buildRankedDictionary(lists map[string]frequency.List) map[string]int {
	rankedDictionary := make(map[string]int)
	for _, list := range lists {
		for index, word := range list.List {
			word = strings.ToLower(word)
			rank := index + 1
			if current, ok := rankedDictionary[word]; !ok || rank < current {
				rankedDictionary[word] = rank
			}
		}
	}
	return rankedDictionary
}
