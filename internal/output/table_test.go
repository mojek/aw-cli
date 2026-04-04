package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestTable(t *testing.T) {
	var buf bytes.Buffer
	rpt := sampleReport()

	if err := Table(&buf, rpt, false); err != nil {
		t.Fatalf("Table: %v", err)
	}

	out := buf.String()

	if !strings.Contains(out, "Programming") {
		t.Error("missing Programming category")
	}
	if !strings.Contains(out, "VS Code") {
		t.Error("missing VS Code title")
	}
	if !strings.Contains(out, "2h 0m") {
		t.Error("missing total duration")
	}
}

func TestBarChart(t *testing.T) {
	bar := RenderBar(0.75, 20)
	if len(bar) == 0 {
		t.Error("empty bar")
	}

	barZero := RenderBar(0, 20)
	if len(barZero) == 0 {
		t.Error("empty zero bar")
	}
}
