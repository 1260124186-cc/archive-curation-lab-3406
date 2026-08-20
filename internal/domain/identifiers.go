package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func StableID(prefix, value string) string {
	digest := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return prefix + "-" + hex.EncodeToString(digest[:6])
}

func RecordID(title, source string) string   { return StableID("rec", strings.TrimSpace(source)) }
func CollectionID(name, theme string) string { return StableID("col", name+"|"+theme) }
func PublicationID(collection string) string { return StableID("pub", collection) }

func ValidIdentifier(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 3 || len(value) > 80 {
		return false
	}
	return !strings.ContainsAny(value, " /\\\n\t")
}
