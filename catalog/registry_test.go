package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistry(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 0}, {ID: 7, LoanDays: 30}})
	if holder, ok := reg.Holder(7); !ok || holder != EarlierLoan {
		t.Fatalf("Holder(7) = %q, %v; want %q, true", holder, ok, EarlierLoan)
	}
	if reg.Total() != 2 || reg.Available() != 1 {
		t.Fatalf("total = %d, available = %d; want 2 and 1", reg.Total(), reg.Available())
	}

	for _, tt := range []struct {
		name   string
		op     func(int, string) error
		id     int
		member string
		want   error
	}{
		{"borrow missing", reg.Borrow, 99, "A", ErrNotFound},
		{"return missing", reg.Return, 99, "A", ErrNotFound},
		{"borrow earlier loan", reg.Borrow, 7, "A", ErrOnLoan},
		{"return available", reg.Return, 0, "A", ErrNotBorrowed},
		{"borrow available", reg.Borrow, 0, "A", nil},
		{"borrow again", reg.Borrow, 0, "B", ErrOnLoan},
		{"return someone else's loan", reg.Return, 0, "B", ErrNotBorrowed},
		{"return own loan", reg.Return, 0, "A", nil},
	} {
		if err := tt.op(tt.id, tt.member); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v; want %v", tt.name, err, tt.want)
		}
	}
	if holder, ok := reg.Holder(0); ok || holder != "" {
		t.Errorf("Holder(0) = %q, %v after return", holder, ok)
	}
	if reg.Available() != 1 {
		t.Errorf("available after return = %d; want 1", reg.Available())
	}
}

func TestRegistryConcurrentBorrow(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 0}})
	start := make(chan struct{})
	results := make(chan error, 100)
	var wg sync.WaitGroup
	for i := range cap(results) {
		wg.Go(func() {
			<-start
			results <- reg.Borrow(0, fmt.Sprintf("member-%d", i))
		})
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case !errors.Is(err, ErrOnLoan):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("%d members borrowed the book; want 1", successes)
	}
}
