package intake

import "strings"

type IntakeStats struct {
	Total   int
	Valid   int
	Invalid int
	Sources map[string]int
}

func SummarizeBatch(items []BatchItem) IntakeStats {
	result := IntakeStats{Total: len(items), Sources: map[string]int{}}
	for _, item := range items {
		if len(ValidateBatch(item)) == 0 {
			result.Valid++
		} else {
			result.Invalid++
		}
		source := strings.ToLower(strings.TrimSpace(item.Source))
		if source != "" {
			result.Sources[source]++
		}
	}
	return result
}

func (stats IntakeStats) Acceptance() float64 {
	if stats.Total == 0 {
		return 0
	}
	return float64(stats.Valid) / float64(stats.Total)
}

func (stats IntakeStats) Healthy() bool { return stats.Total > 0 && stats.Invalid == 0 }
