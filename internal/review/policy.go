package review

import (
	"example.com/archive-curation-lab/internal/domain"
	"strings"
)

type Policy struct {
	MinimumSummary int
	RequiredTags   int
	RequireSource  bool
}

func DefaultPolicy() Policy { return Policy{MinimumSummary: 12, RequiredTags: 1, RequireSource: true} }

func (policy Policy) Check(record domain.Record) []string {
	issues := make([]string, 0)
	if len(strings.TrimSpace(record.Summary)) < policy.MinimumSummary {
		issues = append(issues, "summary too short")
	}
	if len(record.Tags) < policy.RequiredTags {
		issues = append(issues, "tag missing")
	}
	if policy.RequireSource && strings.TrimSpace(record.Source) == "" {
		issues = append(issues, "source missing")
	}
	return issues
}

func (policy Policy) Eligible(record domain.Record) bool { return len(policy.Check(record)) == 0 }
