package publish

import (
	"fmt"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func RenderMarkdown(collection domain.Collection, records []domain.Record) string {
	var builder strings.Builder
	builder.WriteString("# " + collection.Name + "\n\n")
	builder.WriteString(collection.Theme + "\n\n")
	for _, record := range records {
		builder.WriteString(fmt.Sprintf("- **%s** — %s\n", record.Title, strings.Join(record.Tags, ", ")))
	}
	return builder.String()
}
func RenderPlain(records []domain.Record) string {
	lines := make([]string, 0, len(records))
	for _, record := range records {
		lines = append(lines, record.Title)
	}
	return strings.Join(lines, "\n")
}
