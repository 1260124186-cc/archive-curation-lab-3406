package review

import (
	"fmt"
	"sync"

	"example.com/archive-curation-lab/internal/domain"
)

type Queue struct {
	mu    sync.Mutex
	tasks map[string]domain.ReviewTask
}

func NewQueue() *Queue { return &Queue{tasks: make(map[string]domain.ReviewTask)} }

func (queue *Queue) Enqueue(recordID string) domain.ReviewTask {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	taskID := fmt.Sprintf("review-%s", recordID)
	if existing, ok := queue.tasks[taskID]; ok {
		return existing
	}
	task := domain.ReviewTask{ID: taskID, RecordID: recordID, State: "open"}
	queue.tasks[task.ID] = task
	return task
}

func (queue *Queue) Assign(taskID, reviewer string) (domain.ReviewTask, bool) {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	task, ok := queue.tasks[taskID]
	if !ok || task.State != "open" {
		return domain.ReviewTask{}, false
	}
	task.Assignee, task.State = reviewer, "claimed"
	queue.tasks[taskID] = task
	return task, true
}
