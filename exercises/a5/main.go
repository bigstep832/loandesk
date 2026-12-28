package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	numbers := make(chan int)
	go func() {
		defer close(numbers)
		for n := 1; ; n++ {
			select {
			case <-done:
				return
			case numbers <- n:
			}
		}
	}()
	return numbers
}

func main() {
	done := make(chan struct{})
	numbers := produce(done)
	for range 3 {
		fmt.Println(<-numbers)
	}
	close(done)
	for range numbers {
	}
	fmt.Println("producer stopped")
}
