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

func TestReviewWorkflowDoesNotReuseRecordIdentity(t *testing.T) {
	application := New(func() time.Time { return time.Unix(100, 0) })
	first, err := application.ReviewWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	second, err := application.ReviewWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatalf("record identity reused: %s", first.ID)
	}
	if got := len(application.Store.Records()); got != 2 {
		t.Fatalf("stored records = %d, want 2", got)
	}
}
