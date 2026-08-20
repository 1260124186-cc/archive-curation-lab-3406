package catalog

import (
	"sort"

	"example.com/archive-curation-lab/internal/domain"
)

func (store *Store) SavePublication(publication domain.Publication) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.publications[publication.ID] = publication
}

func (store *Store) AcceptedRecords(ids []string) []domain.Record {
	store.mu.RLock()
	defer store.mu.RUnlock()
	accepted := make([]domain.Record, 0, len(ids))
	for _, id := range ids {
		record, ok := store.records[id]
		if ok && record.Status == domain.Accepted {
			accepted = append(accepted, CloneRecord(record))
		}
	}
	return accepted
}

func (store *Store) MarkPublished(ids []string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, id := range ids {
		record := store.records[id]
		if record.Status == domain.Accepted {
			record.Status = domain.Published
			store.records[id] = record
		}
	}
}

// PublishAccepted atomically collects accepted records for the given ids,
// marks them as published and stores the publication. Performing the read
// and the state transition under a single lock guarantees that a concurrent
// review decision cannot change a record's status between the eligibility
// check and the marking step, which previously caused the public count to
// drift away from the actual number of published records.
func (store *Store) PublishAccepted(publication domain.Publication, ids []string) []domain.Record {
	store.mu.Lock()
	defer store.mu.Unlock()
	published := make([]domain.Record, 0, len(ids))
	for _, id := range ids {
		record, ok := store.records[id]
		if !ok || record.Status != domain.Accepted {
			continue
		}
		record.Status = domain.Published
		store.records[id] = record
		published = append(published, CloneRecord(record))
	}
	sort.Slice(published, func(left, right int) bool { return published[left].ID < published[right].ID })
	if len(published) > 0 {
		store.publications[publication.ID] = publication
	}
	return published
}
