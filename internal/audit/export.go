package audit

import (
	"encoding/json"
	"time"
)

func Encode(events []Event) ([]byte, error) { return json.MarshalIndent(events, "", "  ") }
func Decode(data []byte) ([]Event, error) {
	var events []Event
	err := json.Unmarshal(data, &events)
	return events, err
}
func Window(events []Event, start, end time.Time) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if !event.At.Before(start) && event.At.Before(end) {
			result = append(result, event)
		}
	}
	return result
}
