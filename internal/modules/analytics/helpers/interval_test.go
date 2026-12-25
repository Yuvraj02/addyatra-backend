package helpers

import (
	"testing"
	"time"
)

func TestAggregationInterval(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := AggregationInterval(from, from.AddDate(0, 0, 30)); got != IntervalDay {
		t.Fatalf("expected day, got %s", got)
	}
	if got := AggregationInterval(from, from.AddDate(0, 0, 100)); got != IntervalMonth {
		t.Fatalf("expected month, got %s", got)
	}
}

func TestFillAmountSeries(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	filled := FillAmountSeries(from, to, IntervalDay, []AmountPoint{
		{Period: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), Amount: 500},
	})
	if len(filled) != 3 {
		t.Fatalf("expected 3 points, got %d", len(filled))
	}
	if filled[0].Amount != 0 || filled[1].Amount != 500 || filled[2].Amount != 0 {
		t.Fatalf("unexpected fill: %+v", filled)
	}
}
