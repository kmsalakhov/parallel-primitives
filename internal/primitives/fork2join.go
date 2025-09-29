package primitives

import "sync"

func Fork2Join(f1, f2 func()) {
	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()
		f1()
	}()

	f2()

	wg.Wait()
}
