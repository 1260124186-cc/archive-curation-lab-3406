package domain

import "errors"

var (
	ErrInvalidRecord     = errors.New("invalid archive record")
	ErrInvalidTransition = errors.New("invalid record state transition")
	ErrRecordNotFound    = errors.New("archive record not found")
	ErrNotReviewable     = errors.New("record is not ready for review")
	ErrNotPublishable    = errors.New("collection has no accepted records")
)
