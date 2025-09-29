package primitives

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMap(t *testing.T) {
	t.Run("increment", func(t *testing.T) {
		slice := make([]int, 100)
		for i := range slice {
			slice[i] = i * 2
		}

		result := Map(slice, func(a int) int {
			return a + 1
		})

		for i := range slice {
			assert.Equal(t, slice[i]+1, result[i])
		}
	})

	t.Run("to string", func(t *testing.T) {
		slice := make([]int, 100)
		for i := range slice {
			slice[i] = i
		}

		result := Map(slice, strconv.Itoa)

		for i := range slice {
			assert.Equal(t, strconv.Itoa(slice[i]), result[i])
		}
	})
}
