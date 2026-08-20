package publish

import (
	"fmt"
	"time"
)

type Version struct {
	Major     int
	Minor     int
	CreatedAt time.Time
}

func CurrentVersion(at time.Time) Version { return Version{Major: 1, Minor: 0, CreatedAt: at} }
func (version Version) String() string    { return fmt.Sprintf("v%d.%d", version.Major, version.Minor) }
func (version Version) NextMinor(at time.Time) Version {
	version.Minor++
	version.CreatedAt = at
	return version
}
