package app

import (
	"context"
	"testing"
	"time"
)

func TestCancelledPublishDoesNotWriteState(t *testing.T) {
	a := New(func() time.Time { return time.Unix(100, 0) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.PublishWorkflowContext(ctx); err == nil {
		t.Fatal("expected cancellation error")
	}
	if a.Store.PublicationCount() != 0 {
		t.Fatal("publication was written after cancellation")
	}
}
