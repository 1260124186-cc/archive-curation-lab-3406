package intake

import "strings"

type Limits struct {
	MaxTitle   int
	MaxSummary int
	MaxTags    int
}

func DefaultLimits() Limits { return Limits{MaxTitle: 160, MaxSummary: 2000, MaxTags: 12} }
func (limits Limits) Check(item BatchItem) []string {
	issues := make([]string, 0)
	if len([]rune(strings.TrimSpace(item.Title))) > limits.MaxTitle {
		issues = append(issues, "title too long")
	}
	if len([]rune(strings.TrimSpace(item.Summary))) > limits.MaxSummary {
		issues = append(issues, "summary too long")
	}
	if len(item.Tags) > limits.MaxTags {
		issues = append(issues, "too many tags")
	}
	return issues
}
func (limits Limits) Accept(item BatchItem) bool { return len(limits.Check(item)) == 0 }
