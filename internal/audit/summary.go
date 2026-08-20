package audit

import (
	"sort"
	"time"
)

func Actions(events []Event) []string {
	result := make([]string, 0, len(events))
	for _, event := range events {
		result = append(result, event.Action)
	}
	sort.Strings(result)
	return result
}

func Since(events []Event, at time.Time) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if !event.At.Before(at) {
			result = append(result, event)
		}
	}
	return result
}

func Subjects(events []Event) map[string]int {
	result := make(map[string]int)
	for _, event := range events {
		result[event.Subject]++
	}
	return result
}
