package intake

import (
	"encoding/json"
	"fmt"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Manifest struct {
	Version int         `json:"version"`
	Items   []BatchItem `json:"items"`
}

func EncodeManifest(items []BatchItem) ([]byte, error) {
	return json.MarshalIndent(Manifest{Version: 1, Items: items}, "", "  ")
}

func DecodeManifest(data []byte) ([]BatchItem, error) {
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if manifest.Version != 1 {
		return nil, fmt.Errorf("unsupported manifest version")
	}
	return normalizeBatchItems(manifest.Items), nil
}

func ToBatchItem(record domain.Record) BatchItem {
	return BatchItem{Title: record.Title, Source: record.Source, Summary: record.Summary, Tags: append([]string(nil), record.Tags...)}
}

func JoinTags(tags []string) string { return strings.Join(tags, ",") }

func normalizeBatchItems(items []BatchItem) []BatchItem {
	result := make([]BatchItem, len(items))
	copy(result, items)
	return result
}
