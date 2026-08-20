package publish

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func Manifest(records []domain.Record) string {
	lines := make([]string, 0, len(records))
	for _, record := range records {
		lines = append(lines, record.ID+":"+record.Title+":"+strings.Join(record.Tags, ","))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}
