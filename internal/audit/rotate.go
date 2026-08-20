package audit

import "time"

func Trim(events []Event, max int) []Event {
	if max <= 0 || len(events) <= max {
		return append([]Event(nil), events...)
	}
	return append([]Event(nil), events[len(events)-max:]...)
}
func Before(events []Event, at time.Time) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if event.At.Before(at) {
			result = append(result, event)
		}
	}
	return result
}
func NewEvent(action, subject, detail string, at time.Time) Event {
	return Event{At: at, Action: action, Subject: subject, Detail: detail}
}
