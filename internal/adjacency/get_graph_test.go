package adjacency

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetGraphConcurrent(t *testing.T) {
	names := []string{KeyboardQwerty, KeyboardDvorak, KeyboardKeypad, KeyboardMacKeypad, LeetGraph}
	var waitGroup sync.WaitGroup
	for _, name := range names {
		waitGroup.Add(1)
		go func(name string) {
			defer waitGroup.Done()
			graph := GetGraph(name)
			assert.NotEmpty(t, graph.Graph)
		}(name)
	}
	waitGroup.Wait()

	assert.NotZero(t, GetGraph(KeyboardKeypad).CalculateAvgDegree())
}
