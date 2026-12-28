package main

import "fmt"

type Book struct{ ID, LoanDays int }

func ids(books []Book) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, book := range books {
			out <- book.ID
		}
	}()
	return out
}

func main() {
	books := []Book{{42, 0}, {7, 30}, {0, 0}, {18, 5}, {23, 0}, {51, 0}}
	ch := ids(books)
	for {
		id, ok := <-ch
		if !ok {
			fmt.Println("closed")
			break
		}
		fmt.Println("id", id)
	}

	count := 0
	for range ids(books) {
		count++
	}
	fmt.Printf("range saw %d IDs\n", count)
}
