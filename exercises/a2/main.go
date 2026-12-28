package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() { ids <- 42 }()
	fmt.Println(<-ids)

	snapshot := []int{42, 7, 0, 18, 23, 51}
	stream := make(chan int)
	go func() {
		for _, id := range snapshot {
			stream <- id
		}
	}()
	for i := range snapshot {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-stream)
	}
	fmt.Println()
}
