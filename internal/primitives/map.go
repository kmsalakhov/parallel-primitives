package primitives

// Map applies function f to each element of the array in parallel, returning a new slice.
// Note: the overall span is O(n) due to the sequential memory allocation for the result slice,
// which becomes dominant term in span analysis.
func Map[E, R any](array []E, f func(E) R) []R {
	result := make([]R, len(array))

	MapWithBuffer(array, result, f)

	return result
}

func MapInPlace[E any](array []E, f func(E) E) {
	MapWithBuffer(array, array, f)
}

func MapWithBuffer[E any, R any](array []E, resultArray []R, f func(E) R) {
	ParallelFor(0, len(array), func(id int) {
		resultArray[id] = f(array[id])
	})
}
