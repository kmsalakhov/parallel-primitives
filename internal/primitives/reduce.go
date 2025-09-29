package primitives

func Reduce[E any](array []E, f func(left, right E) E) E {
	n := len(array)

	if n < blockSize {
		return ReduceSerial(array, f)
	}

	m := n / 2

	var left, right E
	Fork2Join(
		func() {
			left = Reduce(array[0:m], f)
		},
		func() {
			right = Reduce(array[m:], f)
		},
	)

	return f(left, right)
}

func ReduceSerial[E any](array []E, f func(left, right E) E) E {
	var result E

	n := len(array)

	if n == 0 {
		return result
	}

	result = array[0]
	for i := 1; i < n; i++ {
		result = f(result, array[i])
	}

	return result
}
