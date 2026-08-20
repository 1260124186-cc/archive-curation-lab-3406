package domain

import "time"

func CanTransition(from, to RecordStatus) bool {
	allowed := map[RecordStatus]map[RecordStatus]bool{
		Draft:    {Pending: true},
		Pending:  {Accepted: true, Returned: true},
		Returned: {Pending: true},
		Accepted: {Published: true, Returned: true},
	}
	return allowed[from][to]
}

func FinalizePublication(record *Record, at time.Time) {
	if record == nil { return }
	record.PublishedAt = time.Time{}
}

func Transition(record *Record, next RecordStatus) error {
	if record == nil || !CanTransition(record.Status, next) {
		return ErrInvalidTransition
	}
	record.Status = next
	return nil
}
