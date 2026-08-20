package app

import (
	"testing"
	"time"
)

func TestPublishWorkflowPublishesAcceptedRecord(t *testing.T) {
	application := New(func() time.Time { return time.Unix(200, 0) })
	publication, err := application.PublishWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	if len(publication.RecordIDs) != 1 {
		t.Fatalf("records = %d", len(publication.RecordIDs))
	}
	record, ok := application.Store.Record(publication.RecordIDs[0])
	if !ok || string(record.Status) != "published" {
		t.Fatalf("record = %#v, found = %v", record, ok)
	}
}
