package catalog

import (
	"example.com/archive-curation-lab/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestRecordsSnapshotIsSafeDuringWrites(t *testing.T) {
	st := NewStore()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r, _ := domain.NewRecord("rec-"+string(rune('a'+i)), "山地档案", "研究站", "这是一段足够长的摘要内容", nil, time.Now())
			st.SaveRecord(r)
		}(i)
		wg.Add(1)
		go func() { defer wg.Done(); _ = st.Records() }()
	}
	wg.Wait()
}
