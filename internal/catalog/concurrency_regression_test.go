package catalog

import (
	"sync"
	"testing"

	"example.com/archive-curation-lab/internal/domain"
)

func TestStoreRetainsEveryConcurrentRecord(t *testing.T) {
	store := NewStore()
	const workers = 12
	var group sync.WaitGroup
	group.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer group.Done()
			store.SaveRecord(domain.Record{ID: string(rune('a' + index)), Status: domain.Pending})
		}(i)
	}
	group.Wait()
	if got := len(store.Records()); got != workers {
		t.Fatalf("records = %d, want %d", got, workers)
	}
}
