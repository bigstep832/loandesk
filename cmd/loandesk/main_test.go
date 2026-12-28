package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestRunOutput(t *testing.T) {
	const path = "../../books.csv"
	const want = `Loaded 12 books from ../../books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`
	for _, workers := range []int{1, 2, 8} {
		t.Run(fmt.Sprintf("%d workers", workers), func(t *testing.T) {
			var output strings.Builder
			if err := run(&output, path, workers, 3); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != want {
				t.Errorf("output = %q\nwant     %q", got, want)
			}
		})
	}
}
