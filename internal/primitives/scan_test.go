package primitives

import (
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScan(t *testing.T) {
	t.Run("prefix sums with buffer", func(t *testing.T) {
		const (
			n       = blockSize * 10
			maxRand = 100
		)

		array := make([]int, n)
		for i := range array {
			array[i] = rand.IntN(maxRand)
		}

		expectedArray := make([]int, n)
		for i := 1; i < n; i++ {
			expectedArray[i] = expectedArray[i-1] + array[i-1]
		}

		actualArray := make([]int, n)
		ScanWithBuffer(
			array,
			func(left, right int) int {
				return left + right
			},
			actualArray,
		)

		assert.Equal(t, expectedArray, actualArray)
	})

	t.Run("prefix sums", func(t *testing.T) {
		const (
			n       = blockSize * 10
			maxRand = 100
		)

		array := make([]int, n)
		for i := range array {
			array[i] = rand.IntN(maxRand)
		}

		expectedArray := make([]int, n)
		for i := 1; i < n; i++ {
			expectedArray[i] = expectedArray[i-1] + array[i-1]
		}

		actualArray := Scan(
			array,
			func(left, right int) int {
				return left + right
			},
		)

		assert.Equal(t, expectedArray, actualArray)
	})
}
