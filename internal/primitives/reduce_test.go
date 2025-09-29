package primitives

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReduce(t *testing.T) {
	t.Run("empty sum", func(t *testing.T) {
		var array []int
		result := Reduce(array, func(left, right int) int {
			return left + right
		})

		assert.Zero(t, result)
	})

	t.Run("single sum", func(t *testing.T) {
		const x = 123

		array := []int{x}
		result := Reduce(array, func(left, right int) int {
			return left + right
		})

		assert.Equal(t, x, result)
	})

	t.Run("multi sum", func(t *testing.T) {
		const length = blockSize*10 + 11

		array := make([]int, length)
		for i := range array {
			array[i] = i
		}

		result := Reduce(array, func(left, right int) int {
			return left + right
		})

		assert.Equal(t, (length-1)*length/2, result)
	})
}
