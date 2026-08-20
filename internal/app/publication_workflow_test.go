package app

import (
	"testing"
	"time"

	"example.com/archive-curation-lab/internal/domain"
	"example.com/archive-curation-lab/internal/metrics"
)

func TestPublishWorkflowMetadata(t *testing.T) {
	publishedAt := time.Unix(1700000000, 0).UTC()
	application := New(func() time.Time { return publishedAt })

	publication, err := application.PublishWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	if len(publication.RecordIDs) != 1 {
		t.Fatalf("records = %d", len(publication.RecordIDs))
	}

	record, ok := application.Store.Record(publication.RecordIDs[0])
	if !ok {
		t.Fatal("published record is missing")
	}
	if !record.PublishedAt.Equal(publishedAt) {
		t.Fatalf("record publication time = %v, want %v", record.PublishedAt, publishedAt)
	}
	if len(metrics.PublishedByDay([]domain.Record{record})) != 1 {
		t.Fatal("published record is missing from daily public metrics")
	}

	events := application.Audit.Events()
	if len(events) == 0 || !events[len(events)-1].At.Equal(publishedAt) {
		t.Fatalf("publication audit time = %v, want %v", events[len(events)-1].At, publishedAt)
	}
}
