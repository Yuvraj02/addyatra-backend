package helpers

import "time"

type AmountPoint struct {
	Period time.Time
	Amount int64
}

// FillAmountSeries inserts zero-value buckets for missing periods in [from, to).
func FillAmountSeries(from, to time.Time, interval string, points []AmountPoint) []AmountPoint {
	byPeriod := make(map[int64]int64, len(points))
	for _, p := range points {
		key := TruncatePeriod(p.Period, interval).Unix()
		byPeriod[key] = p.Amount
	}

	out := make([]AmountPoint, 0)
	for cursor := TruncatePeriod(from, interval); cursor.Before(to); cursor = NextPeriod(cursor, interval) {
		out = append(out, AmountPoint{
			Period: cursor,
			Amount: byPeriod[cursor.Unix()],
		})
	}
	return out
}
