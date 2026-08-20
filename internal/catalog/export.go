package catalog

import (
	"encoding/json"
	"sort"

	"example.com/archive-curation-lab/internal/domain"
)

type Snapshot struct {
	Records     []domain.Record     `json:"records"`
	Collections []domain.Collection `json:"collections"`
}

func (store *Store) Snapshot() Snapshot {
	store.mu.RLock()
	defer store.mu.RUnlock()
	// Build both slices while holding the read lock so records and collections
	// are observed at the same logical instant. Without this a concurrent
	// SaveRecord/SaveCollection could let a snapshot pair a brand-new record
	// with a stale collection (or vice-versa), which is the kind of off-by-one
	// the audit workflow reported.
	records := make([]domain.Record, 0, len(store.records))
	for _, record := range store.records {
		records = append(records, CloneRecord(record))
	}
	sort.Slice(records, func(left, right int) bool { return records[left].ID < records[right].ID })
	collections := make([]domain.Collection, 0, len(store.collections))
	for _, collection := range store.collections {
		collection.RecordIDs = append([]string(nil), collection.RecordIDs...)
		collections = append(collections, collection)
	}
	sort.Slice(collections, func(left, right int) bool { return collections[left].ID < collections[right].ID })
	return Snapshot{Records: records, Collections: collections}
}
func (store *Store) Encode() ([]byte, error) { return json.MarshalIndent(store.Snapshot(), "", "  ") }
func Decode(data []byte) (Snapshot, error) {
	var snapshot Snapshot
	err := json.Unmarshal(data, &snapshot)
	return snapshot, err
}
func SortCollections(collections []domain.Collection) []domain.Collection {
	result := append([]domain.Collection(nil), collections...)
	sort.Slice(result, func(left, right int) bool { return result[left].Name < result[right].Name })
	return result
}
