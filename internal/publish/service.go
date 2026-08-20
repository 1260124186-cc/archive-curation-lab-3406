package publish

import (
	"fmt"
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

func (service *Service) Publish(collectionID string) (domain.Publication, error) {
	collection, ok := service.store.Collection(collectionID)
	if !ok {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	records := service.store.AcceptedRecords(collection.RecordIDs)
	if len(records) == 0 {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	ids := make([]string, len(records))
	for index, record := range records {
		ids[index] = record.ID
	}
	publishedAt := service.clock()
	publication := domain.Publication{ID: fmt.Sprintf("pub-%d", publishedAt.UnixNano()), CollectionID: collectionID, RecordIDs: ids, PublishedAt: publishedAt}
	service.store.SavePublication(publication)
	service.store.MarkPublished(ids, publication.PublishedAt)
	return publication, nil
}
