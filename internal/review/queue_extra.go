package review

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func (queue *Queue) Pending() []domain.ReviewTask {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	result := make([]domain.ReviewTask, 0)
	for _, task := range queue.tasks {
		if task.State == "open" || task.State == "claimed" {
			result = append(result, task)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].ID < result[right].ID })
	return result
}

func (queue *Queue) Close(taskID, reason string) bool {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	task, ok := queue.tasks[taskID]
	if !ok || strings.TrimSpace(reason) == "" {
		return false
	}
	task.State, task.Reason = "closed", strings.TrimSpace(reason)
	queue.tasks[taskID] = task
	return true
}

func (queue *Queue) Reopen(taskID string) bool {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	task, ok := queue.tasks[taskID]
	if !ok || task.State != "closed" {
		return false
	}
	task.State, task.Reason = "open", ""
	queue.tasks[taskID] = task
	return true
}
