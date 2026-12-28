package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

func TestCounts(t *testing.T) {
	for _, tt := range []struct {
		name      string
		books     []Book
		available int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{ID: 1}, {ID: 2}}, 2},
		{"all on loan", []Book{{ID: 1, LoanDays: 2}, {ID: 2, LoanDays: 5}}, 0},
		{"only ID zero", []Book{{ID: 0}}, 1},
		{"lecture snapshot", []Book{{ID: 42}, {ID: 7, LoanDays: 30}, {ID: 0}, {ID: 18, LoanDays: 5}, {ID: 23}, {ID: 51}}, 4},
	} {
		for _, workers := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d workers", tt.name, workers), func(t *testing.T) {
				sequential := Sequential(tt.books)
				mutex := WithMutex(tt.books, workers)
				report := Collect(Run(tt.books, workers, nil))
				if err := report.Verify(tt.books); err != nil {
					t.Fatal(err)
				}
				if sequential != tt.available || mutex != tt.available || report.Available != tt.available {
					t.Fatalf("sequential = %d, mutex = %d, channel = %d; want %d", sequential, mutex, report.Available, tt.available)
				}
			})
		}
	}
}

func TestVerifyRejectsMissingOrDuplicateID(t *testing.T) {
	books := []Book{{ID: 0}, {ID: 7}}
	for _, tt := range []struct {
		name   string
		report Report
	}{
		{"missing", Report{Records: 2, Available: 2, Seen: map[int]int{0: 1, 99: 1}}},
		{"duplicate", Report{Records: 2, Available: 2, Seen: map[int]int{0: 2, 7: 1}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.report.Verify(books); err == nil {
				t.Fatal("Verify accepted an invalid report")
			}
		})
	}
}

func TestCancellationWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run([]Book{{ID: 0}, {ID: 7}}, 1, done)
		synctest.Wait()
		close(done)
		synctest.Wait()

		select {
		case _, ok := <-results:
			if ok {
				t.Error("received a result after cancellation")
			}
		default:
			t.Error("results channel remained open after cancellation")
			for range results {
			}
		}
	})
}

func TestCancellationAfterOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run([]Book{{ID: 0}, {ID: 7}, {ID: 42}}, 1, done)
		if result, ok := <-results; !ok || result.ID != 0 {
			t.Errorf("first result = %v, %v; want a result for ID 0", result, ok)
		}
		close(done)
		for range results {
		}
	})
}
