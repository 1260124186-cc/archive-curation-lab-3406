package metrics

import "math"

type Delta struct {
	Before float64
	After  float64
}

func (delta Delta) Change() float64 { return delta.After - delta.Before }
func (delta Delta) Relative() float64 {
	if math.Abs(delta.Before) < 0.000001 {
		return 0
	}
	return delta.Change() / delta.Before
}
func Compare(before, after Snapshot) Delta {
	return Delta{Before: float64(before.Accepted), After: float64(after.Accepted)}
}
