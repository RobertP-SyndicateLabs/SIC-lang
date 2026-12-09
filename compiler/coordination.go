package compiler

import "sync"

// runIndexedUndertakings consolidates the existing
// R4 indexed worker-pool scheduling mechanism.
//
// Callbacks own independent outcome slots.
// Computational and publication policy belongs
// to the caller.
func runIndexedUndertakings(
	count, workers int,
	undertake func(int),
) {
	if count <= 0 {
		return
	}

	if workers < 1 {
		workers = 1
	}

	if workers > count {
		workers = count
	}

	jobs := make(chan int, count)

	var wg sync.WaitGroup
	wg.Add(workers)

	for worker := 0; worker < workers; worker++ {
		go func() {
			defer wg.Done()

			for index := range jobs {
				undertake(index)
			}
		}()
	}

	for index := 0; index < count; index++ {
		jobs <- index
	}

	close(jobs)
	wg.Wait()
}
