package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	outcomes := make(chan Outcome)
	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			for offset := range ids {
				id := ids[(k+offset)%len(ids)]
				outcomes <- Outcome{Member: member, BookID: id, Err: reg.Borrow(id, member)}
			}
		})
	}
	go func() {
		wg.Wait()
		close(outcomes)
	}()

	all := make([]Outcome, 0, len(members)*len(ids))
	for outcome := range outcomes {
		all = append(all, outcome)
	}
	return all
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	summary := Summary{PerMember: make(map[string]int)}
	for _, outcome := range outcomes {
		if outcome.Err != nil {
			summary.Rejected++
		} else {
			summary.Borrowed++
			summary.PerMember[outcome.Member]++
		}
	}
	return summary
}
