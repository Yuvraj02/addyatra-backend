package helpers

import (
	"fmt"
	"time"

	"github.com/addyatra/backend/pkg/errorsx"
)

// ParseRange interprets preset or custom from/to (RFC3339 or YYYY-MM-DD) in UTC.
func ParseRange(preset, fromStr, toStr string, now time.Time) (time.Time, time.Time, error) {
	now = now.UTC()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(24 * time.Hour)

	if fromStr != "" || toStr != "" {
		from, err := parseDay(fromStr)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to, err := parseDay(toStr)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = to.Add(24 * time.Hour)
		if !to.After(from) {
			return time.Time{}, time.Time{}, fmt.Errorf("%w: to must be after from", errorsx.ErrInvalidArgument)
		}
		return from, to, nil
	}

	switch preset {
	case "", "30d", "last_30_days":
		return end.AddDate(0, 0, -30), end, nil
	case "7d", "last_7_days":
		return end.AddDate(0, 0, -7), end, nil
	case "14d", "last_14_days":
		return end.AddDate(0, 0, -14), end, nil
	case "3m", "last_3_months":
		return end.AddDate(0, -3, 0), end, nil
	case "6m", "last_6_months":
		return end.AddDate(0, -6, 0), end, nil
	case "1y", "last_1_year":
		return end.AddDate(-1, 0, 0), end, nil
	default:
		return time.Time{}, time.Time{}, fmt.Errorf("%w: unknown range preset", errorsx.ErrInvalidArgument)
	}
}

func parseDay(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: date required", errorsx.ErrInvalidArgument)
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: invalid date %q", errorsx.ErrInvalidArgument, s)
	}
	return t.UTC(), nil
}
