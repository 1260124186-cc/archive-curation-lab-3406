package publish

import (
	"encoding/json"
	"time"

	"example.com/archive-curation-lab/internal/domain"
)

type PublicEntry struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Tags        []string  `json:"tags"`
	PublishedAt time.Time `json:"published_at"`
}

func Entries(records []domain.Record, at time.Time) []PublicEntry {
	result := make([]PublicEntry, 0, len(records))
	for _, record := range records {
		if record.Status == domain.Accepted || record.Status == domain.Published {
			result = append(result, PublicEntry{ID: record.ID, Title: record.Title, Tags: append([]string(nil), record.Tags...), PublishedAt: at})
		}
	}
	return result
}

func EncodeEntries(records []domain.Record, at time.Time) ([]byte, error) {
	return json.MarshalIndent(Entries(records, at), "", "  ")
}

func DecodeEntries(data []byte) ([]PublicEntry, error) {
	var result []PublicEntry
	err := json.Unmarshal(data, &result)
	return result, err
}
