package domain

import "time"

type Timebox struct {
	Start time.Time
	End   time.Time
}

func NewTimebox(start, end time.Time) Timebox { return Timebox{Start: start, End: end} }
func (box Timebox) Valid() bool {
	return !box.Start.IsZero() && !box.End.IsZero() && box.End.After(box.Start)
}
func (box Timebox) Contains(at time.Time) bool {
	return box.Valid() && !at.Before(box.Start) && at.Before(box.End)
}
func (box Timebox) Duration() time.Duration {
	if !box.Valid() {
		return 0
	}
	return box.End.Sub(box.Start)
}
func (box Timebox) Shift(delta time.Duration) Timebox {
	return Timebox{Start: box.Start.Add(delta), End: box.End.Add(delta)}
}
