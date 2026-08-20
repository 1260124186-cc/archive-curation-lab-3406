package domain

import "time"

type RecordStatus string

const (
	Draft     RecordStatus = "draft"
	Pending   RecordStatus = "pending_review"
	Accepted  RecordStatus = "accepted"
	Returned  RecordStatus = "returned"
	Published RecordStatus = "published"
)

type Record struct {
	ID           string
	Title        string
	Source       string
	Summary      string
	Tags         []string
	Status       RecordStatus
	SubmittedAt  time.Time
	RevisedAt    time.Time
	ReviewTaskID string
}

type Collection struct {
	ID        string
	Name      string
	Theme     string
	RecordIDs []string
	Visible   bool
}

type ReviewTask struct {
	ID       string
	RecordID string
	Assignee string
	State    string
	Reason   string
}

type Publication struct {
	ID           string
	CollectionID string
	RecordIDs    []string
	PublishedAt  time.Time
}
