package catalog

import "example.com/archive-curation-lab/internal/domain"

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
			accepted = append(accepted, record)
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

func (store *Store) Publications() []domain.Publication {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]domain.Publication, 0, len(store.publications))
	for _, publication := range store.publications {
		publication.RecordIDs = append([]string(nil), publication.RecordIDs...)
		result = append(result, publication)
	}
	return result
}
