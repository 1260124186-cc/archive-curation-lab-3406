package intake

import (
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type Service struct {
	store  *catalog.Store
	clock  func() time.Time
	seq    int64
}

func New(store *catalog.Store, clock func() time.Time) *Service {
	return &Service{store: store, clock: clock}
}

func (service *Service) Submit(title, source, summary string, tags []string) (domain.Record, error) {
	id := service.nextID("rec")
	record, err := domain.NewRecord(id, title, source, summary, tags, service.clock())
	if err != nil {
		return domain.Record{}, err
	}
	if err = domain.Transition(&record, domain.Pending); err != nil {
		return domain.Record{}, err
	}
	service.store.SaveRecord(record)
	return record, nil
}

// nextID 用原子序号叠加时钟，保证并发下每条记录 ID 唯一，避免 map 覆盖丢记录。
func (service *Service) nextID(prefix string) string {
	seq := atomic.AddInt64(&service.seq, 1)
	return prefix + "-" + strconv.FormatInt(service.clock().UnixNano(), 10) + "-" + strconv.FormatInt(seq, 10)
}

func SplitTags(raw string) []string { return strings.Split(raw, ",") }
