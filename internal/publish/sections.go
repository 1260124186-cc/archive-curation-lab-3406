package publish

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Section struct {
	Heading string
	Entries []domain.Record
}

func GroupByTag(records []domain.Record) []Section {
	groups := map[string][]domain.Record{}
	for _, record := range records {
		for _, tag := range record.Tags {
			groups[strings.TrimSpace(tag)] = append(groups[strings.TrimSpace(tag)], record)
		}
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sections := make([]Section, 0, len(keys))
	for _, key := range keys {
		sections = append(sections, Section{Heading: key, Entries: groups[key]})
	}
	return sections
}

func RenderSections(sections []Section) string {
	lines := make([]string, 0)
	for _, section := range sections {
		lines = append(lines, "## "+section.Heading)
		for _, record := range section.Entries {
			lines = append(lines, "- "+record.Title)
		}
	}
	return strings.Join(lines, "\n")
}
