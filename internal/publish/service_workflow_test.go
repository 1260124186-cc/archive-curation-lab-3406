package publish

import (
	"testing"
	"time"

	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

func TestPublishServicePreservesPublicationTime(t *testing.T) {
	publishedAt := time.Unix(1700000000, 0).UTC()
	store := catalog.NewStore()
	record := domain.Record{
		ID:      "rec-publish-time",
		Title:   "季节性路径档案",
		Source:  "研究站 A",
		Summary: "整理多位受访者对季节性迁徙路径的口述资料",
		Tags:    []string{"口述", "山地"},
		Status:  domain.Accepted,
	}
	store.SaveRecord(record)
	store.SaveCollection(domain.Collection{
		ID:        "col-publish-time",
		Name:      "季节性路径档案",
		Theme:     "迁徙口述资料",
		RecordIDs: []string{record.ID},
	})

	publication, err := New(store, func() time.Time { return publishedAt }).Publish("col-publish-time")
	if err != nil {
		t.Fatal(err)
	}
	stored, ok := store.Record(publication.RecordIDs[0])
	if !ok {
		t.Fatal("published record is missing")
	}
	if !stored.PublishedAt.Equal(publishedAt) {
		t.Fatalf("stored publication time = %v, want %v", stored.PublishedAt, publishedAt)
	}
}
