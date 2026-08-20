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
	recordOrder  []string
}

func NewStore() *Store {
	return &Store{records: make(map[string]domain.Record), collections: make(map[string]domain.Collection), publications: make(map[string]domain.Publication), recordOrder: make([]string, 0)}
}

func (store *Store) SaveRecord(record domain.Record) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.records[record.ID]; !exists {
		store.recordOrder = append(store.recordOrder, record.ID)
	}
	store.records[record.ID] = record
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
	result := make([]domain.Record, 0, len(store.recordOrder))
	for _, id := range store.recordOrder {
		if record, ok := store.records[id]; ok {
			result = append(result, record)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}
