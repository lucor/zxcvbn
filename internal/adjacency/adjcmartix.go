package adjacency

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sync"

	"go.lucor.dev/zxcvbn/internal/data"
)

const (
	KeyboardQwerty    = "qwerty"
	KeyboardDvorak    = "dvorak"
	KeyboardKeypad    = "keypad"
	KeyboardMacKeypad = "macKeypad"
	LeetGraph         = "l33t"
)

// Graph holds information about different graphs
type Graph struct {
	Graph         map[string][]string
	averageDegree float64
	Name          string
}

var (
	graphs = sync.OnceValue(loadGraphs)
)

func loadGraphs() map[string]Graph {
	keypad := BuildKeypad()
	keypad.averageDegree = keypad.calculateAvgDegree()
	return map[string]Graph{
		KeyboardQwerty:    BuildQwerty(),
		KeyboardDvorak:    BuildDvorak(),
		KeyboardKeypad:    keypad,
		KeyboardMacKeypad: BuildMacKeypad(),
		LeetGraph:         BuildLeet(),
	}
}

// GetGraph returns a named graph, initializing the embedded graphs on first use.
func GetGraph(name string) Graph {
	return graphs()[name]
}

// BuildQwerty builds the Qwerty Graph
func BuildQwerty() Graph {
	return buildGraph("data/Qwerty.json", KeyboardQwerty)
}

// BuildDvorak builds the Dvorak Graph
func BuildDvorak() Graph {
	return buildGraph("data/Dvorak.json", KeyboardDvorak)
}

// BuildKeypad builds the Keypad Graph
func BuildKeypad() Graph {
	return buildGraph("data/Keypad.json", KeyboardKeypad)
}

// BuildMacKeypad builds the Mac Keypad Graph
func BuildMacKeypad() Graph {
	return buildGraph("data/MacKeypad.json", "mac_keypad")
}

// BuildLeet builds the L33T Graph
func BuildLeet() Graph {
	return buildGraph("data/L33t.json", KeyboardKeypad)
}

func buildGraph(path, name string) Graph {
	content, err := fs.ReadFile(data.Assets, path)
	if err != nil {
		panic(fmt.Errorf("read embedded graph %q: %w", path, err))
	}

	var graph Graph
	err = json.Unmarshal(content, &graph)
	if err != nil {
		panic(fmt.Errorf("decode embedded graph %q: %w", path, err))
	}
	graph.Name = name
	return graph
}

// CalculateAvgDegree calclates the average degree between nodes in the graph
// on qwerty, 'g' has degree 6, being adjacent to 'ftyhbv'. '\' has degree 1.
// this calculates the average over all keys.
// TODO double check that i ported this correctly scoring.coffee ln 5
func (adjGrp Graph) CalculateAvgDegree() float64 {
	if adjGrp.averageDegree != float64(0) {
		return adjGrp.averageDegree
	}
	return adjGrp.calculateAvgDegree()
}

func (adjGrp Graph) calculateAvgDegree() float64 {
	var avg float64
	var count float64
	for _, value := range adjGrp.Graph {

		for _, char := range value {
			if len(char) != 0 || char != " " {
				avg += float64(len(char))
				count++
			}
		}

	}

	adjGrp.averageDegree = avg / count

	return adjGrp.averageDegree
}
