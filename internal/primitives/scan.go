package primitives

// Scan is exclusive scan
func Scan[E any](array []E, f func(left, right E) E) []E {
	result := make([]E, len(array))
	ScanWithBuffer(array, f, result)
	return result
}

func ScanWithBuffer[E any](array []E, f func(left, right E) E, result []E) {
	n := len(array)
	if n != len(result) {
		panic("sizes of array and result should be equal")
	}

	if n < blockSize {
		ScanSerialWithBuffer(array, f, result)
		return
	}

	// TODO(kasalakhov): can reduce memory usage to n if don't save elements of the array in sums
	sums := make([]E, 4*n)
	fillSums(1, 0, n, array, f, sums)
	var zero E
	prefixSums(1, 0, n, zero, f, sums, result)
}

func prefixSums[E any](id, left, right int, add E, f func(left, right E) E, sums []E, result []E) {
	if right-left == 1 {
		result[left] = add
		return
	}

	m := (left + right) / 2
	leftSonId, rightSonId := 2*id, 2*id+1
	rightSonAdd := f(add, sums[leftSonId])
	Fork2Join(
		func() {
			prefixSums(leftSonId, left, m, add, f, sums, result)
		},
		func() {
			prefixSums(rightSonId, m, right, rightSonAdd, f, sums, result)
		},
	)
}

// fillSums has O(log(n)) span
func fillSums[E any](id, left, right int, array []E, f func(left, right E) E, result []E) {
	if right-left == 1 {
		result[id] = array[left]
		return
	}

	m := (left + right) / 2
	leftSonId, rightSonId := 2*id, 2*id+1
	Fork2Join(
		func() {
			fillSums(leftSonId, left, m, array, f, result)
		},
		func() {
			fillSums(rightSonId, m, right, array, f, result)
		},
	)

	result[id] = f(result[leftSonId], result[rightSonId])
}

func ScanSerial[E any](array []E, f func(left, right E) E) []E {
	result := make([]E, len(array))
	ScanSerialWithBuffer(array, f, result)
	return result
}

func ScanSerialWithBuffer[E any](array []E, f func(left, right E) E, result []E) {
	n := len(array)

	if n != len(result) {
		panic("lengths of the array and result should be equal")
	}

	var zero E
	result[0] = zero

	for i := 1; i < n; i++ {
		result[i] = f(result[i-1], array[i])
	}
}
