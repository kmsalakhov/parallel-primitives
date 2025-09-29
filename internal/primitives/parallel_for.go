package primitives

import "parallel-primitives/internal/utils"

// NOTE(kasalakhov): won't implement parallelFor with the return of the result due to fundamental issues

// A blockSize just pulled out of thin air
const blockSize = 1000

// ParallelFor executes function f with argument id from [left, right)
func ParallelFor(left, right int, f func(id int)) {
	if right-left < blockSize {
		for i := left; i < right; i++ {
			f(i)
		}
		return
	}

	m := (left + right) / 2
	Fork2Join(
		func() {
			ParallelFor(left, m, f)
		},
		func() {
			ParallelFor(m, right, f)
		},
	)
}

func ParallelForWithStep(left, right, step int, f func(id int)) {
	if right-left < blockSize {
		for i := left; i < right; i++ {
			f(i)
		}
		return
	}

	m := (left + right) / 2
	Fork2Join(
		func() {
			ParallelFor(left, m, f)
		},
		func() {
			ParallelFor(m, right, f)
		},
	)
}

// BlockedFor parallel executes function f with arguments
func BlockedFor(block, left, right int, f func(from, to int)) {
	ParallelFor(0, utils.Ceil(right-left, block), func(id int) {
		from := max(left, id*block)
		to := min(right, (id+1)*block)

		f(from, to)
	})
}
