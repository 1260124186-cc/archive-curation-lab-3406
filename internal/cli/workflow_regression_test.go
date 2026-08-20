package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestIntakeWorkflowStillReportsCompletion(t *testing.T) {
	var output bytes.Buffer
	if err := Run([]string{"archivectl", "workflow", "intake"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "intake complete") {
		t.Fatalf("output = %q", output.String())
	}
}
