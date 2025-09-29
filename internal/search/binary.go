package search

// Binary returns min index id: predicate(id) == 1
func Binary(n int, predicate func(id int) bool) int {
	left := -1
	right := n

	// (left, right]
	for left+1 != right {
		m := (left + right) / 2

		if predicate(m) {
			right = m
		} else {
			left = m
		}
	}

	return right
}
