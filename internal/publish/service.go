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
	if err := ValidateCollection(collection); err != nil {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	publishedAt := service.clock()
	publication := domain.Publication{ID: fmt.Sprintf("pub-%d", publishedAt.UnixNano()), CollectionID: collectionID, PublishedAt: publishedAt}
	// Collect accepted records and flip them to published under one lock so a
	// concurrent review decision cannot shrink the set between the eligibility
	// check and the marking step. The publication only records ids that were
	// actually transitioned, keeping the published count consistent with the
	// store state.
	published := service.store.PublishAccepted(publication, collection.RecordIDs)
	if len(published) == 0 {
		return domain.Publication{}, domain.ErrNotPublishable
	}
	ids := make([]string, len(published))
	for index, record := range published {
		ids[index] = record.ID
	}
	publication.RecordIDs = ids
	return publication, nil
}
