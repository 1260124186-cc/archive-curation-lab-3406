package app

import (
	"testing"
	"time"
)

func TestRepeatedPublishWorkflowKeepsHistoricalRecords(t *testing.T) {
	application := New(func() time.Time { return time.Unix(1_900_000_000, 0) })
	if _, err := application.PublishWorkflow(); err != nil {
		t.Fatal(err)
	}
	if _, err := application.PublishWorkflow(); err != nil {
		t.Fatal(err)
	}
	if got := len(application.Store.Records()); got != 2 {
		t.Fatalf("records after two publishes = %d, want 2", got)
	}
	if got := len(application.Store.Publications()); got != 2 {
		t.Fatalf("publications after two publishes = %d, want 2", got)
	}
}
