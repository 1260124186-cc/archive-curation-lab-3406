package intake

import (
	"fmt"
	"strings"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type Service struct {
	store *catalog.Store
	clock func() time.Time
}

func New(store *catalog.Store, clock func() time.Time) *Service {
	return &Service{store: store, clock: clock}
}

func (service *Service) Submit(title, source, summary string, tags []string) (domain.Record, error) {
	id := domain.RecordID(title, source)
	if id == "" {
		id = fmt.Sprintf("rec-%d", service.clock().UnixNano())
	}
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

func SplitTags(raw string) []string { return strings.Split(raw, ",") }
