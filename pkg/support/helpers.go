// Package support holds small helpers shared by the pipeline's packages.
package support

import (
	"runtime"
	"sync"
)

// Parallel runs work for 0..n-1 on all processors. setup is called once per
// worker, so that work can own scratch buffers. Results must not depend on
// which worker ran an index. A panic in work is raised again in the caller
// once every worker has stopped.
func Parallel(n int, setup func() func(i int)) {
	next := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var panicValue any
	for range min(n, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			defer func() {
				if r := recover(); r != nil {
					mu.Lock()
					if panicValue == nil {
						panicValue = r
					}
					mu.Unlock()
					// Keep draining so that the feeder does not block.
					for range next {
					}
				}
			}()
			work := setup()
			for i := range next {
				work(i)
			}
		})
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
	if panicValue != nil {
		panic(panicValue)
	}
}
