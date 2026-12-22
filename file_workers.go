package main

import (
	"runtime"
	"sync"
)

// parseFiles lets workers reuse their line buffers across files. The window
// bounds both pending results and read-ahead if an early file is slow.
func parseFiles[T any](count, limit int, parse func(*lineReader, int) T, merge func(int, T) error) error {
	n := min(count, limit, runtime.GOMAXPROCS(0))
	if n == 0 {
		return nil
	}
	window := min(count, 4*n)
	results := make([]chan T, window)
	jobs := make(chan int, window)
	for i := range results {
		results[i] = make(chan T, 1)
		jobs <- i
	}
	var long longLine
	var workers sync.WaitGroup
	for range n {
		workers.Go(func() {
			reader := lineReader{long: &long}
			for i := range jobs {
				results[i%window] <- parse(&reader, i)
			}
		})
	}
	defer workers.Wait()
	defer close(jobs)
	for i := range count {
		if err := merge(i, <-results[i%window]); err != nil {
			return err
		}
		if i+window < count {
			jobs <- i + window
		}
	}
	return nil
}
