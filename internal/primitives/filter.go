package primitives

func FilterSerial[E any](array []E, predicate func(elem E) bool) []E {
	var result []E
	for i := range array {
		if predicate(array[i]) {
			result = append(result, array[i])
		}
	}
	return result
}

func Filter[E any](array []E, predicate func(elem E) bool) []E {
	n := len(array)

	if n < blockSize {
		return FilterSerial(array, predicate)
	}

	// TODO(kasalakhov): implement
	return FilterSerial(array, predicate)
}
