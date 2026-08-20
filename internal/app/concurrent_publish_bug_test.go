package app

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentPublishWorkflowKeepsSharedStateConsistent(t *testing.T) {
	var ticks int64
	clock := func() time.Time {
		return time.Unix(1700000000, atomic.AddInt64(&ticks, 1))
	}
	application := New(clock)
	const workers = 24
	start := make(chan struct{})
	results := make(chan error, workers)
	var group sync.WaitGroup
	group.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer group.Done()
			<-start
			_, err := application.PublishWorkflow()
			results <- err
		}()
	}
	close(start)
	group.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := len(application.Store.Records()); got != workers {
		t.Fatalf("records = %d, want %d", got, workers)
	}
	if got := len(application.Audit.Events()); got != workers*3 {
		t.Fatalf("audit events = %d, want %d", got, workers*3)
	}
}
