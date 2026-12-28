package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/bigstep832/loandesk/catalog"
)

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	books, err := catalog.LoadCSV(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	sequential := catalog.Sequential(books)
	report := catalog.Collect(catalog.Run(books, workers, nil))
	mutex := catalog.WithMutex(books, workers)
	if err := report.Verify(books); err != nil {
		return err
	}
	if mutex != sequential {
		return fmt.Errorf("counts disagree: sequential %d, channel %d, mutex %d", sequential, report.Available, mutex)
	}

	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)
	fmt.Fprintln(w, "Records", report.Records)
	fmt.Fprintln(w, "Sequential", sequential)
	fmt.Fprintln(w, "Channel", report.Available)
	fmt.Fprintln(w, "Mutex", mutex)
	fmt.Fprintln(w, "Every ID seen once: true")

	done := make(chan struct{})
	results := catalog.Run(books, workers, done)
	<-results
	close(done)
	for range results {
	}
	fmt.Fprintln(w, "Cancelled run stopped")

	ids := make([]int, len(books))
	for i, book := range books {
		ids[i] = book.ID
	}
	names := make([]string, members)
	for i := range names {
		names[i] = fmt.Sprintf("member-%d", i+1)
	}
	reg := catalog.NewRegistry(books)
	outcomes := catalog.Simulate(reg, names, ids)
	summary := catalog.Summarize(outcomes)
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(books))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintln(w, "Available after simulation", reg.Available())
	for _, outcome := range outcomes {
		if outcome.Err == nil {
			if err := reg.Return(outcome.BookID, outcome.Member); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintln(w, "Available after returns", reg.Available())
	return err
}

func main() {
	flags := flag.NewFlagSet("loandesk", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("file", "books.csv", "catalog path")
	workers := flags.Int("workers", 4, "number of workers")
	members := flags.Int("members", 3, "number of members")
	err := flags.Parse(os.Args[1:])
	if err == flag.ErrHelp {
		flags.SetOutput(os.Stderr)
		flags.Usage()
		return
	}
	if err == nil {
		err = run(os.Stdout, *path, *workers, *members)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "loandesk:", err)
		os.Exit(1)
	}
}
