package review

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Assignment struct {
	Reviewer string
	TaskIDs  []string
}

func AssignBalanced(tasks []domain.ReviewTask, reviewers []string) []Assignment {
	result := make([]Assignment, 0, len(reviewers))
	for _, reviewer := range reviewers {
		result = append(result, Assignment{Reviewer: strings.TrimSpace(reviewer), TaskIDs: []string{}})
	}
	for index, task := range tasks {
		if len(result) == 0 {
			break
		}
		result[index%len(result)].TaskIDs = append(result[index%len(result)].TaskIDs, task.ID)
	}
	return result
}
func SortAssignments(assignments []Assignment) []Assignment {
	result := append([]Assignment(nil), assignments...)
	sort.Slice(result, func(left, right int) bool { return result[left].Reviewer < result[right].Reviewer })
	return result
}
func (assignment Assignment) Load() int { return len(assignment.TaskIDs) }
