package audit

import (
	"sync"
	"testing"
	"time"
)

func TestEventsSnapshotIsSafeDuringWrites(t *testing.T) {
	l := New()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); l.Add("x", "y", "z", time.Now()) }()
		go func() { defer wg.Done(); _ = l.Events() }()
	}
	wg.Wait()
}
