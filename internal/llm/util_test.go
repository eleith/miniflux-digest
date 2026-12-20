package llm

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProcessInChunksPreservesSuccessfulAndFailedItems(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	results, failures := ProcessInChunks(items, 2, func(chunk []int) (int, error) {
		if chunk[0] == 3 || chunk[0] == 7 {
			return 0, errors.New("provider unavailable")
		}
		sum := 0
		for _, item := range chunk {
			sum += item
		}
		return sum, nil
	})

	require.ElementsMatch(t, []int{3, 11, 9}, results)
	require.Len(t, failures, 1)
	require.ElementsMatch(t, []int{3, 4, 7, 8}, failures["Processing Error"])
}

func TestProcessInChunksDoesNotCallWorkerForEmptyInput(t *testing.T) {
	results, failures := ProcessInChunks(nil, 2, func([]int) (int, error) {
		t.Error("worker called for empty input")
		return 0, nil
	})
	require.Empty(t, results)
	require.Empty(t, failures)
}
