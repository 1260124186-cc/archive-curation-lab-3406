package review

import (
	"example.com/archive-curation-lab/internal/catalog"
	"example.com/archive-curation-lab/internal/domain"
)

type Service struct {
	store *catalog.Store
	queue *Queue
}

func New(store *catalog.Store, queue *Queue) *Service { return &Service{store: store, queue: queue} }

func (service *Service) Request(recordID string) (domain.ReviewTask, error) {
	record, ok := service.store.Record(recordID)
	if !ok {
		return domain.ReviewTask{}, domain.ErrRecordNotFound
	}
	if record.Status != domain.Pending {
		return domain.ReviewTask{}, domain.ErrNotReviewable
	}
	task := service.queue.Enqueue(recordID)
	record.ReviewTaskID = task.ID
	service.store.SaveRecord(record)
	return task, nil
}

func (service *Service) Decide(recordID string, accept bool, reason string) error {
	record, ok := service.store.Record(recordID)
	if !ok {
		return domain.ErrRecordNotFound
	}
	next := domain.Returned
	if accept {
		next = domain.Accepted
	}
	if err := domain.Transition(&record, next); err != nil {
		return err
	}
	// 决议完成后释放复核任务句柄，避免残留的 ReviewTaskID 把已通过记录挡在发布清单之外
	record.ReviewTaskID = ""
	service.store.SaveRecord(record)
	return nil
}
