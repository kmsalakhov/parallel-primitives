package primitives

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParallelFor(t *testing.T) {
	t.Run("set x to array", func(t *testing.T) {
		const (
			n = blockSize * 10
			x = 123
		)

		array := make([]int, n)
		expectedArray := make([]int, n)
		for i := range expectedArray {
			expectedArray[i] = x
		}

		ParallelFor(0, n, func(id int) {
			array[id] = x
		})

		assert.Equal(t, expectedArray, array)
	})
}

func TestBlockedFor(t *testing.T) {
	t.Run("sum blocks", func(t *testing.T) {
		const (
			length = 10
			block  = 3
		)

		array := make([]int, length)
		for i := range length {
			array[i] = i
		}

		sums := make([]int, length/block)

		BlockedFor(blockSize, 1, 10, func(from, to int) {
			for i := from; i < to; i++ {
				sums[from/blockSize] += from
			}
		})
	})
}
