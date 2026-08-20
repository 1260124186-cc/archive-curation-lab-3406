package review

import (
	"sort"
	"time"
)

type DecisionHistory struct{ entries []Decision }

func (history *DecisionHistory) Add(decision Decision) {
	history.entries = append(history.entries, decision)
}
func (history *DecisionHistory) Entries() []Decision {
	result := append([]Decision(nil), history.entries...)
	sort.Slice(result, func(left, right int) bool { return result[left].At.Before(result[right].At) })
	return result
}
func (history *DecisionHistory) ForRecord(recordID string) []Decision {
	result := make([]Decision, 0)
	for _, entry := range history.entries {
		if entry.RecordID == recordID {
			result = append(result, entry)
		}
	}
	return result
}
func (history *DecisionHistory) LastAt() time.Time {
	entries := history.Entries()
	if len(entries) == 0 {
		return time.Time{}
	}
	return entries[len(entries)-1].At
}
