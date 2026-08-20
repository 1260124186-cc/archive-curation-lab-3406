package app

import (
	"example.com/archive-curation-lab/internal/domain"
	"testing"
	"time"
)

func TestWorkflowSnapshotDoesNotMutateLiveCollection(t *testing.T) {
	a := New(func() time.Time { return time.Unix(100, 0) })
	a.Store.SaveCollection(domain.Collection{ID: "col-1", RecordIDs: []string{"rec-1"}})
	s := a.ExportSnapshot()
	s.Collections[0].RecordIDs[0] = "changed"
	got, _ := a.Store.Collection("col-1")
	if got.RecordIDs[0] != "rec-1" {
		t.Fatal("snapshot leaked into application state")
	}
}
