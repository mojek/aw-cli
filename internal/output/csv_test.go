package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestCSV(t *testing.T) {
	var buf bytes.Buffer
	rpt := sampleReport()

	if err := CSV(&buf, rpt); err != nil {
		t.Fatalf("CSV: %v", err)
	}

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")

	if !strings.Contains(lines[0], "section,key,duration_seconds,duration") {
		t.Errorf("header = %s", lines[0])
	}

	// 2 categories + 1 title + 1 app = 4 data lines + 1 header
	if len(lines) != 5 {
		t.Errorf("lines = %d, want 5", len(lines))
	}
}
