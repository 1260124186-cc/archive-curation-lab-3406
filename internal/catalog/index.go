package catalog

import (
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Index struct {
	byTag    map[string]map[string]bool
	bySource map[string]map[string]bool
}

func NewIndex() *Index {
	return &Index{byTag: make(map[string]map[string]bool), bySource: make(map[string]map[string]bool)}
}

func (index *Index) Add(record domain.Record) {
	for _, tag := range record.Tags {
		key := canonicalTagKey(tag)
		if index.byTag[key] == nil {
			index.byTag[key] = map[string]bool{}
		}
		index.byTag[key][record.ID] = true
	}
	source := strings.ToLower(record.Source)
	if index.bySource[source] == nil {
		index.bySource[source] = map[string]bool{}
	}
	index.bySource[source][record.ID] = true
}

func (index *Index) ByTag(tag string) []string {
	return index.keys(index.byTag[canonicalTagKey(tag)])
}

// canonicalTagKey mirrors domain.NormalizeTags so the index is queried with
// the same case- and whitespace-insensitive key it was built with.
func canonicalTagKey(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
}
func (index *Index) BySource(source string) []string {
	return index.keys(index.bySource[strings.ToLower(strings.TrimSpace(source))])
}
func (index *Index) keys(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	return result
}
