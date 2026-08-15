package util

import (
	"os"
	"time"
)

// LoadTimezone returns a *time.Location based on the PTN_TIMEZONE env var
// or the provided tz string. Falls back to time.Local.
func LoadTimezone(tz string) *time.Location {
	if tz == "" {
		tz = os.Getenv("PTN_TIMEZONE")
	}
	if tz == "" || tz == "local" {
		return time.Local
	}
	if tz == "UTC" {
		return time.UTC
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Local
	}
	return loc
}

// BOD returns the beginning of the day for t in its location.
func BOD(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// EOD returns the end of the day (23:59:59) for t in its location.
func EOD(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 23, 59, 59, 0, t.Location())
}
