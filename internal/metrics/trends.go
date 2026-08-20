package metrics

import (
	"sort"
	"time"

	"example.com/archive-curation-lab/internal/domain"
)

type DayCount struct {
	Day   time.Time
	Count int
}

func PublishedByDay(records []domain.Record) []DayCount {
	counts := make(map[time.Time]int)
	for _, record := range records {
		if record.Status == domain.Published {
			day := record.PublishedAt.Truncate(24 * time.Hour)
			counts[day]++
		}
	}
	result := make([]DayCount, 0, len(counts))
	for day, count := range counts {
		result = append(result, DayCount{Day: day, Count: count})
	}
	sort.Slice(result, func(left, right int) bool { return result[left].Day.Before(result[right].Day) })
	return result
}

func AcceptanceRate(records []domain.Record) float64 {
	if len(records) == 0 {
		return 0
	}
	accepted := 0
	for _, record := range records {
		if record.Status == domain.Accepted || record.Status == domain.Published {
			accepted++
		}
	}
	return float64(accepted) / float64(len(records))
}
