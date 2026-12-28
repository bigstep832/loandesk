package main

import (
	"fmt"
	"sync"
)

type Book struct{ ID, LoanDays int }

func main() {
	books := []Book{{42, 0}, {7, 30}, {0, 0}, {18, 5}, {23, 0}, {51, 0}}
	fees := make([]int, len(books))
	var wg sync.WaitGroup
	for i, book := range books {
		wg.Go(func() {
			fees[i] = book.LoanDays * 100
		})
	}
	wg.Wait()

	total := 0
	for i, book := range books {
		fmt.Printf("book %d: %d tenge\n", book.ID, fees[i])
		total += fees[i]
	}
	fmt.Printf("total: %d tenge\n", total)
}
