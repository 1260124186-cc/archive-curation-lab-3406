package intake

import (
	"testing"
	"time"
)

func TestSubmitBatchPreservesDistinctRecords(t *testing.T) {
	store := NewBatchStore()
	service := New(store, FixedClock(time.Unix(1_900_000_000, 0)))
	result := service.SubmitBatch([]BatchItem{
		{Title: "山地口述一", Source: "研究站 A", Summary: "记录第一组受访者的季节性迁徙资料", Tags: []string{"口述"}},
		{Title: "山地口述二", Source: "研究站 B", Summary: "记录第二组受访者的季节性迁徙资料", Tags: []string{"口述"}},
		{Title: "山地口述三", Source: "研究站 C", Summary: "记录第三组受访者的季节性迁徙资料", Tags: []string{"口述"}},
	})
	if len(result.Created) != 3 {
		t.Fatalf("created = %d, want 3", len(result.Created))
	}
	if got := len(store.Records()); got != 3 {
		t.Fatalf("stored records = %d, want 3", got)
	}
}
