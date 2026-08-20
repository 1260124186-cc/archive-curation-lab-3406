package intake

import (
	"encoding/csv"
	"io"
	"strings"
)

func ParseCSV(reader io.Reader) ([]BatchItem, error) {
	records, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, err
	}
	result := make([]BatchItem, 0, len(records))
	for _, row := range records {
		if !completeRow(row) {
			continue
		}
		result = append(result, BatchItem{Title: row[0], Source: row[1], Summary: row[2], Tags: SplitTags(row[3])})
	}
	return result, nil
}
func FormatCSV(items []BatchItem) string {
	var builder strings.Builder
	writer := csv.NewWriter(&builder)
	for _, item := range items {
		_ = writer.Write([]string{item.Title, item.Source, item.Summary, JoinTags(item.Tags)})
	}
	writer.Flush()
	return builder.String()
}
