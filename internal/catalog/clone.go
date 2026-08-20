package catalog

import "example.com/archive-curation-lab/internal/domain"

func CloneRecord(record domain.Record) domain.Record {
	clone := record
	clone.Tags = append([]string(nil), record.Tags...)
	return clone
}

func CloneRecords(records []domain.Record) []domain.Record {
	result := make([]domain.Record, 0, len(records))
	for _, record := range records {
		result = append(result, CloneRecord(record))
	}
	return result
}

func RecordIDs(records []domain.Record) []string {
	ids := make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return ids
}

func CloneCollection(collection domain.Collection) domain.Collection { return collection }
