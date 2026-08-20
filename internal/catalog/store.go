package catalog

import (
	"sort"
	"sync"

	"example.com/archive-curation-lab/internal/domain"
)

type Store struct {
	mu           sync.RWMutex
	records      map[string]domain.Record
	collections  map[string]domain.Collection
	publications map[string]domain.Publication
}

func NewStore() *Store {
	return &Store{records: make(map[string]domain.Record), collections: make(map[string]domain.Collection), publications: make(map[string]domain.Publication)}
}

func (store *Store) SaveRecord(record domain.Record) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if previous, exists := store.records[record.ID]; exists {
		record.SubmittedAt = previous.SubmittedAt
		record.Tags = mergeTags(previous.Tags, record.Tags)
	}
	store.records[record.ID] = record
}

func mergeTags(previous, current []string) []string {
	merged := make([]string, 0, len(previous)+len(current))
	merged = append(merged, previous...)
	for _, tag := range current {
		seen := false
		for _, existing := range merged {
			if existing == tag {
				seen = true
				break
			}
		}
		if !seen {
			merged = append(merged, tag)
		}
	}
	return merged
}

func (store *Store) Record(id string) (domain.Record, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	record, ok := store.records[id]
	return record, ok
}

func (store *Store) Records() []domain.Record {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]domain.Record, 0, len(store.records))
	for _, record := range store.records {
		result = append(result, record)
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}
