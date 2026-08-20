package domain

import "strings"

type Visibility string

const (
	Private Visibility = "private"
	Curated Visibility = "curated"
	Open    Visibility = "open"
)

func ParseVisibility(value string) Visibility {
	return Visibility(strings.ToLower(strings.TrimSpace(value)))
}
func (visibility Visibility) Valid() bool {
	return visibility == Private || visibility == Curated || visibility == Open
}
func (visibility Visibility) Public() bool   { return visibility == Open }
func (visibility Visibility) CanShare() bool { return visibility == Curated || visibility == Open }
func (visibility Visibility) Next() Visibility {
	switch visibility {
	case Private:
		return Curated
	case Curated:
		return Open
	default:
		return Open
	}
}
func (visibility Visibility) String() string { return string(visibility) }

func (visibility Visibility) Rank() int {
	switch visibility {
	case Private:
		return 0
	case Curated:
		return 1
	case Open:
		return 2
	default:
		return -1
	}
}
func MorePublic(left, right Visibility) Visibility {
	if left.Rank() >= right.Rank() {
		return left
	}
	return right
}
func CanDowngrade(left, right Visibility) bool {
	return left.Valid() && right.Valid() && right.Rank() <= left.Rank()
}
