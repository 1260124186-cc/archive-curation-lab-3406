package domain

import (
	"fmt"
	"strings"
	"time"
)

type Metadata struct {
	Language string
	Region   string
	Period   string
	Rights   string
}

func DefaultMetadata() Metadata {
	return Metadata{Language: "zh", Region: "unknown", Period: "undated", Rights: "research-use"}
}

func (metadata Metadata) Validate() error {
	if strings.TrimSpace(metadata.Language) == "" || strings.TrimSpace(metadata.Region) == "" {
		return fmt.Errorf("metadata language and region are required")
	}
	return nil
}

func (metadata Metadata) Label() string {
	return strings.Join([]string{metadata.Language, metadata.Region, metadata.Period}, " / ")
}

func (metadata Metadata) WithPeriod(period string) Metadata {
	metadata.Period = strings.TrimSpace(period)
	return metadata
}

type Attribution struct {
	Collector string
	Reviewed  time.Time
	SourceURL string
}

func (attribution Attribution) IsComplete() bool {
	return strings.TrimSpace(attribution.Collector) != "" && !attribution.Reviewed.IsZero()
}
