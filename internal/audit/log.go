package audit

import (
	"sync"
	"time"
)

type Event struct {
	At      time.Time
	Action  string
	Subject string
	Detail  string
}
type Log struct {
	mu     sync.RWMutex
	events []Event
}

func New() *Log { return &Log{} }

func (log *Log) Add(action, subject, detail string, at time.Time) {
	log.mu.Lock()
	defer log.mu.Unlock()
	log.events = append(log.events, Event{At: at, Action: action, Subject: subject, Detail: detail})
}

func (log *Log) Events() []Event {
	log.mu.RLock()
	defer log.mu.RUnlock()
	result := make([]Event, len(log.events))
	copy(result, log.events)
	return result
}

func (log *Log) Empty() bool { return len(log.Events()) == 0 }
