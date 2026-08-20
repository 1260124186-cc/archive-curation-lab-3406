package app

import (
	"context"
	"time"

	"example.com/archive-curation-lab/internal/audit"
	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
	"example.com/archive-curation-lab/internal/intake"
	"example.com/archive-curation-lab/internal/metrics"
	"example.com/archive-curation-lab/internal/publish"
	"example.com/archive-curation-lab/internal/review"
	"example.com/archive-curation-lab/internal/search"
)

type Application struct {
	Store   *catalog.Store
	Intake  *intake.Service
	Review  *review.Service
	Publish *publish.Service
	Search  *search.Service
	Audit   *audit.Log
	now     func() time.Time
}

func New(now func() time.Time) *Application {
	store := catalog.NewStore()
	queue := review.NewQueue()
	return &Application{Store: store, Intake: intake.New(store, now), Review: review.New(store, queue), Publish: publish.New(store, now), Search: search.New(store), Audit: audit.New(), now: now}
}

func (application *Application) IntakeWorkflow() (domain.Record, error) {
	record, err := application.Intake.Submit("山地田野口述记录", "研究站 A", "整理多位受访者对季节性迁徙路径的口述资料", []string{"口述", "山地"})
	if err != nil {
		return domain.Record{}, err
	}
	if _, err = application.Review.Request(record.ID); err != nil {
		return domain.Record{}, err
	}
	application.Audit.Add("intake", record.ID, "queued for review", application.now())
	return record, nil
}

func (application *Application) ReviewWorkflow() (domain.Record, error) {
	record, err := application.IntakeWorkflow()
	if err != nil {
		return domain.Record{}, err
	}
	if err = application.Review.Decide(record.ID, true, "evidence complete"); err != nil {
		return domain.Record{}, err
	}
	record, _ = application.Store.Record(record.ID)
	application.Audit.Add("review", record.ID, "accepted", application.now())
	return record, nil
}

func (application *Application) PublishWorkflow() (domain.Publication, error) {
	record, err := application.ReviewWorkflow()
	if err != nil {
		return domain.Publication{}, err
	}
	collection := domain.Collection{ID: "col-seasonal-routes", Name: "季节性路径档案", Theme: "迁徙口述资料", RecordIDs: []string{record.ID}}
	application.Store.SaveCollection(collection)
	publication, err := application.Publish.Publish(collection.ID)
	if err != nil {
		return domain.Publication{}, err
	}
	application.Audit.Add("publish", publication.ID, "manifest created", application.now())
	_ = metrics.Summarize(application.Store.Records())
	return publication, nil
}

func (application *Application) PublishWorkflowContext(ctx context.Context) (domain.Publication, error) {
	record, err := application.ReviewWorkflow()
	if err != nil {
		return domain.Publication{}, err
	}
	collection := domain.Collection{ID: "col-context", Name: "可取消集合", Theme: "迁徙口述资料", RecordIDs: []string{record.ID}}
	application.Store.SaveCollection(collection)
	return application.Publish.PublishContext(ctx, collection.ID)
}
