package intake

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func ParseCSV(reader io.Reader) ([]BatchItem, error) {
	records, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, err
	}
	result := make([]BatchItem, 0, len(records))
	for rowNumber, row := range records {
		if !completeRow(row) {
			return nil, fmt.Errorf("malformed CSV row %d: expected title,source,summary,tags", rowNumber+1)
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

func completeRow(row []string) bool {
	return len(row) == 4
}
