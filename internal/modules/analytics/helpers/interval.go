package helpers

import "time"

const (
	IntervalDay   = "day"
	IntervalMonth = "month"
)

// AggregationInterval picks day vs month buckets from the selected window length.
func AggregationInterval(from, to time.Time) string {
	if to.Sub(from) > 90*24*time.Hour {
		return IntervalMonth
	}
	return IntervalDay
}

// TruncatePeriod aligns a timestamp to the aggregation bucket in UTC.
func TruncatePeriod(t time.Time, interval string) time.Time {
	t = t.UTC()
	if interval == IntervalMonth {
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// NextPeriod advances one aggregation bucket.
func NextPeriod(t time.Time, interval string) time.Time {
	if interval == IntervalMonth {
		return t.AddDate(0, 1, 0)
	}
	return t.AddDate(0, 0, 1)
}

// PreviousWindow returns a window of equal length immediately before [from, to).
func PreviousWindow(from, to time.Time) (time.Time, time.Time) {
	duration := to.Sub(from)
	return from.Add(-duration), from
}
