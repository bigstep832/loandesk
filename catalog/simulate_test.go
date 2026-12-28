package catalog

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestSimulate(t *testing.T) {
	file, err := os.Open("../books.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	books, err := LoadCSV(file)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int, len(books))
	for i, book := range books {
		ids[i] = book.ID
	}

	for _, count := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("%d members", count), func(t *testing.T) {
			members := make([]string, count)
			attempts := make(map[string]map[int]int)
			for i := range members {
				members[i] = fmt.Sprintf("member-%d", i)
				attempts[members[i]] = make(map[int]int)
			}

			reg := NewRegistry(books)
			outcomes := Simulate(reg, members, ids)
			winners := make(map[int]string)
			perMember := make(map[string]int)
			for _, outcome := range outcomes {
				if attempts[outcome.Member] == nil {
					t.Fatalf("unexpected member %q", outcome.Member)
				}
				attempts[outcome.Member][outcome.BookID]++
				if outcome.Err != nil {
					if !errors.Is(outcome.Err, ErrOnLoan) {
						t.Errorf("unexpected error: %v", outcome.Err)
					}
					continue
				}
				if previous, found := winners[outcome.BookID]; found {
					t.Errorf("book %d lent to both %s and %s", outcome.BookID, previous, outcome.Member)
				}
				winners[outcome.BookID] = outcome.Member
				perMember[outcome.Member]++
			}
			for _, member := range members {
				for _, id := range ids {
					if got := attempts[member][id]; got != 1 {
						t.Errorf("%s tried book %d %d times; want 1", member, id, got)
					}
				}
			}
			summary := Summarize(outcomes)
			if len(outcomes) != len(ids)*count || summary.Borrowed != 7 || summary.Rejected != len(ids)*count-7 ||
				!reflect.DeepEqual(summary.PerMember, perMember) {
				t.Fatalf("%d outcomes, summary = %+v", len(outcomes), summary)
			}
			for _, book := range books {
				want := EarlierLoan
				if book.Available() {
					want = winners[book.ID]
				}
				if holder, ok := reg.Holder(book.ID); !ok || holder != want || want == "" {
					t.Errorf("Holder(%d) = %q, %v; want %q, true", book.ID, holder, ok, want)
				}
			}
		})
	}
}
