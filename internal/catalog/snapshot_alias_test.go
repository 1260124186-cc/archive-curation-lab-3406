package catalog

import (
	"example.com/archive-curation-lab/internal/domain"
	"testing"
)

func TestSnapshotCollectionIDsAreIndependent(t *testing.T) {
	st := NewStore()
	st.SaveCollection(domain.Collection{ID: "col-1", RecordIDs: []string{"rec-1"}})
	snap := st.Snapshot()
	snap.Collections[0].RecordIDs[0] = "rec-other"
	got, _ := st.Collection("col-1")
	if got.RecordIDs[0] != "rec-1" {
		t.Fatalf("live collection mutated: %#v", got.RecordIDs)
	}
}
