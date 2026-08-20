package search

import (
	"strings"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type Service struct{ store *catalog.Store }

func New(store *catalog.Store) *Service { return &Service{store: store} }

func (service *Service) Find(query string) []domain.Record {
	needle := strings.ToLower(strings.TrimSpace(query))
	matches := []domain.Record{}
	for _, record := range service.store.Records() {
		if strings.Contains(strings.ToLower(record.Title+" "+record.Summary+" "+strings.Join(record.Tags, " ")), needle) {
			matches = append(matches, record)
		}
	}
	return matches
}
