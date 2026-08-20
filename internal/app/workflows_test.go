package app

import (
	"testing"
	"time"
)

func TestPublishWorkflowMarksRecordPublished(t *testing.T) {
	application := New(func() time.Time { return time.Unix(100, 0) })
	publication, err := application.PublishWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	if len(publication.RecordIDs) != 1 {
		t.Fatalf("records = %d", len(publication.RecordIDs))
	}
}
