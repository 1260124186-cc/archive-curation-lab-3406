package catalog

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func (store *Store) Collections() []domain.Collection {
	store.mu.RLock()
	defer store.mu.RUnlock()
	result := make([]domain.Collection, 0, len(store.collections))
	for _, collection := range store.collections {
		collection.RecordIDs = append([]string(nil), collection.RecordIDs...)
		result = append(result, collection)
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

func (store *Store) VisibleCollections() []domain.Collection {
	result := make([]domain.Collection, 0)
	for _, collection := range store.Collections() {
		if collection.Visible {
			result = append(result, collection)
		}
	}
	return result
}

func CollectionContains(collection domain.Collection, recordID string) bool {
	for _, id := range collection.RecordIDs {
		if strings.TrimSpace(id) == strings.TrimSpace(recordID) {
			return true
		}
	}
	return false
}

func AddUniqueID(ids []string, id string) []string {
	if CollectionContains(domain.Collection{RecordIDs: ids}, id) {
		return ids
	}
	return append(ids, id)
}
