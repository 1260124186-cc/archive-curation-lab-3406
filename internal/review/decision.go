package review

import (
	"strings"
	"time"

	"example.com/archive-curation-lab/internal/domain"
)

type Decision struct {
	RecordID string
	Accepted bool
	Reviewer string
	Reason   string
	At       time.Time
}

func Accept(recordID, reviewer, reason string, at time.Time) Decision {
	return Decision{RecordID: recordID, Accepted: true, Reviewer: strings.TrimSpace(reviewer), Reason: strings.TrimSpace(reason), At: at}
}

func Return(recordID, reviewer, reason string, at time.Time) Decision {
	return Decision{RecordID: recordID, Accepted: false, Reviewer: strings.TrimSpace(reviewer), Reason: strings.TrimSpace(reason), At: at}
}

func (decision Decision) Valid() bool {
	return decision.RecordID != "" && decision.Reviewer != "" && decision.Reason != "" && !decision.At.IsZero()
}

func Apply(record *domain.Record, decision Decision) error {
	if record == nil || !decision.Valid() || record.ID != decision.RecordID {
		return domain.ErrInvalidTransition
	}
	next := domain.Returned
	if decision.Accepted {
		next = domain.Accepted
	}
	return domain.Transition(record, next)
}
