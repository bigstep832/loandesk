package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, book := range books {
		select {
		case <-done:
			return
		case jobs <- book:
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for book := range jobs {
		result := Result{ID: book.ID, Available: book.Available()}
		select {
		case <-done:
			return
		case results <- result:
		}
	}
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	jobs := make(chan Book)
	results := make(chan Result)
	var wg sync.WaitGroup
	wg.Go(func() { feed(books, jobs, done) })
	for range workers {
		wg.Go(func() { worker(jobs, results, done) })
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for result := range results {
		report.Records++
		report.Seen[result.ID]++
		if result.Available {
			report.Available++
		}
	}
	return report
}

func (r Report) Verify(books []Book) error {
	for _, book := range books {
		if count := r.Seen[book.ID]; count != 1 {
			return fmt.Errorf("expected one result for id %d, got %d", book.ID, count)
		}
	}
	if r.Records != len(books) || len(r.Seen) != len(books) {
		return fmt.Errorf("expected %d records and unique IDs, got %d records and %d unique IDs", len(books), r.Records, len(r.Seen))
	}
	if expected := Sequential(books); r.Available != expected {
		return fmt.Errorf("expected %d available books, got %d", expected, r.Available)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
