package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	ids   map[int]struct{}
	mu    sync.Mutex // Protects loans and each check-and-update of its entries.
	loans map[int]string
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{
		ids:   make(map[int]struct{}, len(books)),
		loans: make(map[int]string),
	}
	for _, book := range books {
		r.ids[book.ID] = struct{}{}
		if book.LoanDays > 0 {
			r.loans[book.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	if _, exists := r.ids[id]; !exists {
		return ErrNotFound
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	if _, exists := r.ids[id]; !exists {
		return ErrNotFound
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if holder, onLoan := r.loans[id]; !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, onLoan := r.loans[id]
	return holder, onLoan
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.ids) - len(r.loans)
}

func (r *Registry) Total() int {
	return len(r.ids)
}
