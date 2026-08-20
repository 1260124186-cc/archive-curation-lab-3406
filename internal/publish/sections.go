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
	grouped := map[string]map[string]bool{}
	for _, record := range records {
		for _, tag := range record.Tags {
			heading := canonicalTagHeading(tag)
			if heading == "" {
				continue
			}
			if groups[heading] == nil {
				groups[heading] = []domain.Record{}
				grouped[heading] = map[string]bool{}
			}
			// A record carrying duplicate canonical tag variants (for example
			// "River" and "RIVER") must not be listed twice under the same
			// topic in the published sections.
			if grouped[heading][record.ID] {
				continue
			}
			grouped[heading][record.ID] = true
			groups[heading] = append(groups[heading], record)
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

// canonicalTagHeading mirrors domain.NormalizeTags so published sections share
// the same case- and whitespace-insensitive identity as the catalog index and
// the suggestion engine.
func canonicalTagHeading(tag string) string {
	return strings.ToLower(strings.TrimSpace(tag))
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
