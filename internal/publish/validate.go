package publish

import (
	"fmt"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func ValidateCollection(collection domain.Collection) error {
	if strings.TrimSpace(collection.ID) == "" || strings.TrimSpace(collection.Name) == "" {
		return fmt.Errorf("collection identity is required")
	}
	if len(collection.RecordIDs) == 0 {
		return domain.ErrNotPublishable
	}
	return nil
}

func IsPublic(publication domain.Publication) bool {
	return publication.ID != "" && len(publication.RecordIDs) > 0
}
