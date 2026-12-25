package helpers

import (
	"testing"
	"time"
)

func TestParseRangePresets(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	from, to, err := ParseRange("7d", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if to.Sub(from) != 7*24*time.Hour {
		t.Fatalf("expected 7 days, got %v", to.Sub(from))
	}
}

func TestParseCustomRange(t *testing.T) {
	from, to, err := ParseRange("", "2026-11-01", "2026-11-30", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if from.Format("2006-01-02") != "2026-11-01" {
		t.Fatalf("from=%v", from)
	}
	if to.Format("2006-01-02") != "2026-12-01" {
		t.Fatalf("to exclusive end=%v", to)
	}
}
