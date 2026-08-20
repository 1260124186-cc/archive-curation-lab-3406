package domain

import (
	"testing"
	"time"
)

func TestRecordTransitionsFromPendingToAccepted(t *testing.T) {
	record, err := NewRecord("rec-1", "口述资料", "研究站", "这是一段足够长的资料摘要内容", nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = Transition(&record, Pending); err != nil {
		t.Fatal(err)
	}
	if err = Transition(&record, Accepted); err != nil {
		t.Fatal(err)
	}
	if record.Status != Accepted {
		t.Fatalf("status = %s", record.Status)
	}
}
