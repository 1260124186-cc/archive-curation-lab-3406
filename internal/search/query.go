package search

import (
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Query struct {
	Text   string
	Tags   []string
	Status domain.RecordStatus
}

func ParseQuery(text string) Query {
	result := Query{}
	for _, token := range strings.Fields(text) {
		if strings.HasPrefix(token, "tag:") {
			result.Tags = append(result.Tags, strings.TrimPrefix(token, "tag:"))
		} else if strings.HasPrefix(token, "status:") {
			result.Status = domain.RecordStatus(strings.TrimPrefix(token, "status:"))
		} else {
			result.Text = strings.TrimSpace(result.Text + " " + token)
		}
	}
	return result
}

func MatchQuery(record domain.Record, query Query) bool {
	if query.Status != "" && record.Status != query.Status {
		return false
	}
	if query.Text != "" && !strings.Contains(strings.ToLower(record.Title+" "+record.Summary), strings.ToLower(query.Text)) {
		return false
	}
	for _, tag := range query.Tags {
		if !domain.ContainsFold(record.Tags, tag) {
			return false
		}
	}
	return true
}

func FilterQuery(records []domain.Record, query Query) []domain.Record {
	result := make([]domain.Record, 0)
	for _, record := range records {
		if MatchQuery(record, query) {
			result = append(result, record)
		}
	}
	return result
}
