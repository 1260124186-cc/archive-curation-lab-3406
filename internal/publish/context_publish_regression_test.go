package publish

import (
	"context"
	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
	"testing"
	"time"
)

func TestPublishContextHonorsCancellation(t *testing.T) {
	st := catalog.NewStore()
	r, _ := domain.NewRecord("rec-1", "山地档案", "研究站", "这是一段足够长的摘要内容", nil, time.Now())
	_ = domain.Transition(&r, domain.Pending)
	_ = domain.Transition(&r, domain.Accepted)
	st.SaveRecord(r)
	st.SaveCollection(domain.Collection{ID: "col", RecordIDs: []string{r.ID}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New(st, time.Now).PublishContext(ctx, "col"); err == nil {
		t.Fatal("expected cancellation")
	}
}
