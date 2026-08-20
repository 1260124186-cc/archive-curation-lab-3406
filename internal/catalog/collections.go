package catalog

import "example.com/archive-curation-lab/internal/domain"

func (store *Store) SaveCollection(collection domain.Collection) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.collections[collection.ID] = collection
}

func (store *Store) Collection(id string) (domain.Collection, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	collection, ok := store.collections[id]
	return collection, ok
}

func (store *Store) AddRecord(collectionID, recordID string) bool {
	store.mu.Lock()
	defer store.mu.Unlock()
	collection, exists := store.collections[collectionID]
	if !exists {
		return false
	}
	for _, id := range collection.RecordIDs {
		if id == recordID {
			return true
		}
	}
	collection.RecordIDs = append(collection.RecordIDs, recordID)
	store.collections[collectionID] = collection
	return true
}
