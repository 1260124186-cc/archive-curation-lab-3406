package publish

import (
	"strconv"
	"sync/atomic"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type Service struct {
	store *catalog.Store
	clock func() time.Time
	seq   int64
}

func New(store *catalog.Store, clock func() time.Time) *Service {
	return &Service{store: store, clock: clock}
}

func (service *Service) Publish(collectionID string) (domain.Publication, error) {
	collection, ok := service.store.Collection(collectionID)
	if !ok {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	// 在 Store 的同一把锁内完成取记录、存发布、标记已发布，
	// 避免并发发布之间互相覆盖 Accepted 记录或漏标状态。
	records, ok := service.store.PublishAccepted(collection.RecordIDs)
	if !ok || len(records) == 0 {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	ids := make([]string, len(records))
	for index, record := range records {
		ids[index] = record.ID
	}
	publication := domain.Publication{ID: service.nextID("pub"), CollectionID: collectionID, RecordIDs: ids, PublishedAt: service.clock()}
	service.store.SavePublication(publication)
	return publication, nil
}

// nextID 用原子序号叠加时钟，保证并发下每次发布的清单 ID 唯一。
func (service *Service) nextID(prefix string) string {
	seq := atomic.AddInt64(&service.seq, 1)
	return prefix + "-" + strconv.FormatInt(service.clock().UnixNano(), 10) + "-" + strconv.FormatInt(seq, 10)
}
