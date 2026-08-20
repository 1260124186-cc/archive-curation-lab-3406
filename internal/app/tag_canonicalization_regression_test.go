package app

import (
	"reflect"
	"testing"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
	"example.com/archive-curation-lab/internal/publish"
	"example.com/archive-curation-lab/internal/search"
)

func TestTagVariantsStayCanonicalAcrossCatalogSearchAndPublication(t *testing.T) {
	record, err := domain.NewRecord(
		"rec-tag-variants", "River field notes", "Archive", "A sufficiently descriptive field archive summary",
		[]string{" River ", "RIVER", "oral"}, time.Now(),
	)
	if err != nil {
		t.Fatalf("NewRecord() error = %v", err)
	}
	assertCanonicalTagViews(t, record, []string{"oral", "river"})
}

func TestDistinctCanonicalTagsRemainSearchableAndSeparate(t *testing.T) {
	record, err := domain.NewRecord(
		"rec-distinct-tags", "Map field notes", "Archive", "A sufficiently descriptive field archive summary",
		[]string{"maps", "oral"}, time.Now(),
	)
	if err != nil {
		t.Fatalf("NewRecord() error = %v", err)
	}
	assertCanonicalTagViews(t, record, []string{"maps", "oral"})
}

func assertCanonicalTagViews(t *testing.T, record domain.Record, wantHeadings []string) {
	t.Helper()

	index := catalog.NewIndex()
	index.Add(record)
	if got := index.ByTag(record.Tags[0]); !reflect.DeepEqual(got, []string{record.ID}) {
		t.Fatalf("ByTag() = %#v, want one canonical match for %q", got, record.ID)
	}

	prefix := record.Tags[0][:2]
	if got := search.Suggestions([]domain.Record{record}, prefix, 0); !reflect.DeepEqual(got, []string{record.Tags[0]}) {
		t.Fatalf("Suggestions() = %#v, want []string{%q}", got, record.Tags[0])
	}

	sections := publish.GroupByTag([]domain.Record{record})
	if len(sections) != len(wantHeadings) {
		t.Fatalf("GroupByTag() headings = %#v, want %d sections", sections, len(wantHeadings))
	}
	for index, section := range sections {
		if section.Heading != wantHeadings[index] {
			t.Fatalf("section %d heading = %q, want %q", index, section.Heading, wantHeadings[index])
		}
		if !reflect.DeepEqual(section.Entries, []domain.Record{record}) {
			t.Fatalf("section %q entries = %#v, want one record", section.Heading, section.Entries)
		}
	}
}
