package epsilon

import (
	"parallel-primitives/internal/functions"
	"parallel-primitives/internal/primitives"
	"parallel-primitives/internal/search"
)

func Eps(array []int, s int) int {
	// sum [0, 2^i)
	i := 1
	// O(log(j) * log(j)) span, O(1 + 2 + 4 + ... 2j = 4j) work
	// TODO(kasalakhov): change to reduce from [2^(i - 1), 2^i), so work = j < 4j
	for ; i <= len(array); i *= 2 {
		sum := primitives.Reduce(array, functions.Sum)
		if sum > s {
			break
		}
	}

	// O(log(j) * log(j)) span, j + j/2 + j/4 + j/8 = 2j, so work O(j)
	return search.Binary(
		1<<i,
		func(id int) bool {
			return primitives.Reduce(array[:id+1], functions.Sum) >= s
		},
	)
}
