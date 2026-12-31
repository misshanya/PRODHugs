package models

import (
	"testing"
	"time"
)

func TestHolidayCapacity(t *testing.T) {
	moscow := time.FixedZone("MSK", 3*3600)
	start := time.Date(2026, 12, 31, 0, 0, 0, 0, moscow)
	end := time.Date(2027, 1, 2, 0, 0, 0, 0, moscow)
	for purchased := int32(1); purchased <= MaxHugSlots; purchased++ {
		for _, at := range []time.Time{start, start.Add(24 * time.Hour), end.Add(-time.Nanosecond)} {
			if n, until := EffectiveSlots(purchased, at); n != 15 || until == nil || !until.Equal(end) {
				t.Fatalf("holiday: %d %v", n, until)
			}
		}
		for _, at := range []time.Time{start.Add(-time.Nanosecond), end, end.AddDate(1, 0, 0)} {
			if n, until := EffectiveSlots(purchased, at); n != purchased || until != nil {
				t.Fatalf("outside holiday: %d %v", n, until)
			}
		}
	}
}
