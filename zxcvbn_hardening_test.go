package zxcvbn

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEstimateRejectsInvalidUTF8(t *testing.T) {
	for _, password := range []string{
		string([]byte{0xff}),
		string([]byte{'a', 0xc3}),
	} {
		_, err := Estimate(password)
		assert.Error(t, err)
	}
}

func TestEstimateLengthLimit(t *testing.T) {
	score, err := Estimate(strings.Repeat("\U0001F642", maxPasswordCodePoints))
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, score, 0)
	assert.LessOrEqual(t, score, 4)

	_, err = Estimate(strings.Repeat("\U0001F642", maxPasswordCodePoints+1))
	assert.EqualError(t, err, "password exceeds 256 Unicode code points")
}

func TestEstimateEmptyPassword(t *testing.T) {
	score, err := Estimate("")
	assert.NoError(t, err)
	assert.Zero(t, score)
}

func TestEstimateConcurrentFirstUse(t *testing.T) {
	const firstUseEnvironmentVariable = "ZXCVBN_TEST_CONCURRENT_FIRST_USE"
	if os.Getenv(firstUseEnvironmentVariable) != "1" {
		command := exec.Command(os.Args[0], "-test.run=^TestEstimateConcurrentFirstUse$")
		command.Env = append(os.Environ(), firstUseEnvironmentVariable+"=1")
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("concurrent first-use test failed: %v\n%s", err, output)
		}
		return
	}

	const callers = 32
	start := make(chan struct{})
	results := make(chan int, callers)
	errors := make(chan error, callers)
	var wait sync.WaitGroup
	for range callers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			score, err := Estimate("p@ssw0rd")
			if err != nil {
				errors <- err
				return
			}
			results <- score
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	close(errors)

	for err := range errors {
		t.Errorf("Estimate returned an error: %v", err)
	}
	for score := range results {
		assert.Equal(t, 0, score)
	}
}
