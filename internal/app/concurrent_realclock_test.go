package app

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// 真实时钟下并发发布，验证不会因 ID 碰撞或竞态丢失记录与审计事件。
func TestConcurrentPublishWithRealClockRetainsAll(t *testing.T) {
	application := New(time.Now)
	const workers = 32
	var group sync.WaitGroup
	group.Add(workers)
	var failures int64
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		go func() {
			defer group.Done()
			<-start
			if _, err := application.PublishWorkflow(); err != nil {
				atomic.AddInt64(&failures, 1)
			}
		}()
	}
	close(start)
	group.Wait()

	if failures > 0 {
		t.Fatalf("%d workers returned an error", failures)
	}
	if got := len(application.Store.Records()); got != workers {
		t.Fatalf("records = %d, want %d", got, workers)
	}
	if got := len(application.Audit.Events()); got != workers*3 {
		t.Fatalf("audit events = %d, want %d", got, workers*3)
	}
}
