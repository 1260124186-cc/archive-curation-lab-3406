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
	return Snapshot{Records: CloneRecords(store.Records()), Collections: store.Collections()}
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
