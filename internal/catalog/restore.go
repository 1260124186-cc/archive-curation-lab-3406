package catalog

import "example.com/archive-curation-lab/internal/domain"

func (store *Store) Restore(snapshot Snapshot) {
	for _, record := range snapshot.Records {
		store.SaveRecord(CloneRecord(record))
	}
	for _, collection := range snapshot.Collections {
		store.SaveCollection(CloneCollection(collection))
	}
}
func (store *Store) ReplaceRecords(records []domain.Record) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.records = make(map[string]domain.Record, len(records))
	for _, record := range records {
		store.records[record.ID] = CloneRecord(record)
	}
}
func (store *Store) RemoveRecord(id string) bool {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.records[id]; !ok {
		return false
	}
	delete(store.records, id)
	return true
}
