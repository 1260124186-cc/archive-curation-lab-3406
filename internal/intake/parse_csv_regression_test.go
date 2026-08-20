package intake

import (
	"strings"
	"testing"
)

func TestParseCSVRejectsShortRows(t *testing.T) {
	_, err := ParseCSV(strings.NewReader("only,title,fields\n"))
	if err == nil {
		t.Fatal("expected malformed row error")
	}
}
func TestParseCSVStillParsesValidRows(t *testing.T) {
	items, err := ParseCSV(strings.NewReader("title,source,a sufficiently long summary,tags\n"))
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%v err=%v", items, err)
	}
}
