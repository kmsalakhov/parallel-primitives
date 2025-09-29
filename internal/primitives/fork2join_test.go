package primitives

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestFork2Join(t *testing.T) {
	t.Run("array sum", func(t *testing.T) {
		array := make([]int, 20)
		for i := range array {
			array[i] = 10 + i
		}

		var left, right int
		Fork2Join(
			func() {
				for i := range len(array) / 2 {
					left += array[i]
				}
			},
			func() {
				for i := len(array) / 2; i < len(array); i++ {
					right += array[i]
				}
			},
		)

		assert.Equal(t, (10+(10+len(array)-1))*len(array)/2, left+right)
	})
}
