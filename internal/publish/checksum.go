package publish

import (
	"crypto/sha256"
	"encoding/hex"
)

func Checksum(text string) string {
	digest := sha256.Sum256([]byte(text))
	return hex.EncodeToString(digest[:])
}
func SameContent(left, right string) bool { return Checksum(left) == Checksum(right) }
func ShortChecksum(text string) string {
	value := Checksum(text)
	if len(value) > 12 {
		return value[:12]
	}
	return value
}
