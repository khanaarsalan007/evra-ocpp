package session

import (
	"math"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
)

// ComputeTotalEnergyWh sums positive deltas between consecutive points in points[0:cutoffExclusive].
func ComputeTotalEnergyWh(points []meterPoint, cutoffExclusive int) float64 {
	if cutoffExclusive <= 1 {
		return 0
	}
	if cutoffExclusive > len(points) {
		cutoffExclusive = len(points)
	}
	var sum float64
	for i := 1; i < cutoffExclusive; i++ {
		d := points[i].ValueWh - points[i-1].ValueWh
		if d > 0 {
			sum += d
		}
	}
	if sum < 0 {
		return 0
	}
	return math.Round(sum*100) / 100
}

// RecomputeMeterOutcome sets Anomalies and TotalEnergyWh from current readings.
func RecomputeMeterOutcome(s *models.Session) {
	points := MeterPointsForSession(s)
	anomalies, firstIdx := AnalyzeMeterPath(points)
	s.Anomalies = anomalies
	cutoff := exclusiveCutoff(firstIdx, len(points))
	energy := ComputeTotalEnergyWh(points, cutoff)
	if s.TotalEnergyWh == nil {
		t := new(float64)
		*t = energy
		s.TotalEnergyWh = t
	} else {
		*s.TotalEnergyWh = energy
	}
}

func BuildBillingResult(s *models.Session) models.BillingResult {
	points := MeterPointsForSession(s)
	anomalies, firstIdx := AnalyzeMeterPath(points)
	cutoff := exclusiveCutoff(firstIdx, len(points))
	energy := ComputeTotalEnergyWh(points, cutoff)

	readingsUsed := countReadingsBeforeCutoff(s.MeterReadings, points, cutoff)

	return models.BillingResult{
		SessionID:     s.ID,
		TransactionID: s.TransactionID,
		ChargerID:     s.ChargerID,
		State:         s.State,
		StartTime:     s.StartTime,
		StopTime:      s.StopTime,
		TotalEnergyWh: energy,
		HasAnomalies:  len(anomalies) > 0,
		Anomalies:     append([]models.Anomaly(nil), anomalies...),
		ReadingsUsed:  readingsUsed,
		ReadingsTotal: len(s.MeterReadings),
	}
}

// countReadingsBeforeCutoff counts meter readings used for billing (strictly before first faulting point).
func countReadingsBeforeCutoff(readings []models.MeterReading, points []meterPoint, cutoffExclusive int) int {
	if cutoffExclusive <= 0 || len(points) == 0 {
		return 0
	}
	if cutoffExclusive >= len(points) {
		return len(readings)
	}
	limit := points[cutoffExclusive].Timestamp
	n := 0
	for _, r := range readings {
		if r.Timestamp.Before(limit) {
			n++
		}
	}
	return n
}
