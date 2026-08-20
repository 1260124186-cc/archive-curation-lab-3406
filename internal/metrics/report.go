package metrics

import "example.com/archive-curation-lab/internal/domain"

type Snapshot struct {
	Total     int
	Pending   int
	Accepted  int
	Published int
}

func Summarize(records []domain.Record) Snapshot {
	report := Snapshot{Total: len(records)}
	for _, record := range records {
		switch record.Status {
		case domain.Pending:
			report.Pending++
		case domain.Accepted:
			report.Accepted++
		case domain.Published:
			report.Published++
		}
	}
	return report
}
