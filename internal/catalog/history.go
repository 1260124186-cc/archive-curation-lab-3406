package catalog

import (
	"sort"
	"sync"
	"time"
)

type Change struct {
	RecordID string
	From     string
	To       string
	At       time.Time
	Actor    string
}
type History struct {
	mu      sync.RWMutex
	changes []Change
}

func NewHistory() *History { return &History{} }

func (history *History) Add(change Change) {
	history.mu.Lock()
	defer history.mu.Unlock()
	history.changes = append(history.changes, change)
}

func (history *History) ForRecord(recordID string) []Change {
	history.mu.RLock()
	defer history.mu.RUnlock()
	result := make([]Change, 0)
	for _, change := range history.changes {
		if change.RecordID == recordID {
			result = append(result, change)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].At.Before(result[right].At) })
	return result
}

func (history *History) Count() int {
	history.mu.RLock()
	defer history.mu.RUnlock()
	return len(history.changes)
}
