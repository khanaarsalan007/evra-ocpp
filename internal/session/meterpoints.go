package session

import (
	"sort"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
)

type meterPoint struct {
	Timestamp time.Time
	ValueWh   float64
}

func mergeMeterPoints(startTime time.Time, startWh float64, readings []models.MeterReading) []meterPoint {
	out := make([]meterPoint, 0, len(readings)+1)
	out = append(out, meterPoint{Timestamp: startTime, ValueWh: startWh})
	for _, r := range readings {
		out = append(out, meterPoint{Timestamp: r.Timestamp, ValueWh: r.ValueWh})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Timestamp.Equal(out[j].Timestamp) {
			return i < j
		}
		return out[i].Timestamp.Before(out[j].Timestamp)
	})
	dedupe := out[:0]
	for _, p := range out {
		if len(dedupe) > 0 {
			prev := dedupe[len(dedupe)-1]
			if prev.Timestamp.Equal(p.Timestamp) && prev.ValueWh == p.ValueWh {
				continue
			}
		}
		dedupe = append(dedupe, p)
	}
	return dedupe
}

// SortDedupeReadings sorts by timestamp and removes exact (timestamp, value) duplicates.
func SortDedupeReadings(readings []models.MeterReading) []models.MeterReading {
	if len(readings) == 0 {
		return nil
	}
	cp := append([]models.MeterReading(nil), readings...)
	sort.SliceStable(cp, func(i, j int) bool {
		if cp[i].Timestamp.Equal(cp[j].Timestamp) {
			return cp[i].ValueWh < cp[j].ValueWh
		}
		return cp[i].Timestamp.Before(cp[j].Timestamp)
	})
	out := make([]models.MeterReading, 0, len(cp))
	for _, r := range cp {
		if len(out) > 0 {
			prev := out[len(out)-1]
			if prev.Timestamp.Equal(r.Timestamp) && prev.ValueWh == r.ValueWh {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// MeterPointsForSession merges start, meter readings, and optional stop meter into sorted points.
func MeterPointsForSession(s *models.Session) []meterPoint {
	rs := make([]models.MeterReading, len(s.MeterReadings))
	copy(rs, s.MeterReadings)
	if s.StopTime != nil && s.StopMeterWh != nil {
		rs = append(rs, models.MeterReading{Timestamp: *s.StopTime, ValueWh: *s.StopMeterWh})
	}
	rs = SortDedupeReadings(rs)
	return mergeMeterPoints(s.StartTime, s.StartMeterWh, rs)
}
