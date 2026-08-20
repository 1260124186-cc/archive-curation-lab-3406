package intake

import (
	"fmt"
	"strings"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type BatchItem struct {
	Title   string
	Source  string
	Summary string
	Tags    []string
}
type BatchResult struct {
	Created  []domain.Record
	Rejected []string
}

func (service *Service) SubmitBatch(items []BatchItem) BatchResult {
	result := BatchResult{Created: make([]domain.Record, 0, len(items)), Rejected: make([]string, 0)}
	for _, item := range normalizeBatch(items) {
		record, err := service.Submit(item.Title, item.Source, item.Summary, item.Tags)
		if err != nil {
			result.Rejected = append(result.Rejected, strings.TrimSpace(item.Title))
			continue
		}
		result.Created = append(result.Created, record)
	}
	return result
}

func ImportLine(service *Service, line string) (domain.Record, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 4 {
		return domain.Record{}, fmt.Errorf("expected title|source|summary|tags")
	}
	return service.Submit(parts[0], parts[1], parts[2], SplitTags(parts[3]))
}

func NewBatchStore() *catalog.Store { return catalog.NewStore() }

func FixedClock(at time.Time) func() time.Time { return func() time.Time { return at } }

func normalizeBatch(items []BatchItem) []BatchItem {
	result := make([]BatchItem, len(items))
	copy(result, items)
	return result
}
