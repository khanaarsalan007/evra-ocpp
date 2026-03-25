package session

import (
	"fmt"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
)

const gapDuration = 15 * time.Minute

// AnalyzeMeterPath runs detection on merged start + readings (sorted, deduped points).
// Returns anomalies in discovery order and firstAnomalyPointIndex: exclusive index into points
// where billing must stop (all points with index < first are valid for deltas).
// If no anomaly, firstAnomalyPointIndex is -1.
func AnalyzeMeterPath(points []meterPoint) ([]models.Anomaly, int) {
	if len(points) == 0 {
		return nil, -1
	}
	var anomalies []models.Anomaly
	firstFault := -1

	// Gap: start to first point after start (index 0 is start meter)
	if len(points) > 1 {
		if points[1].Timestamp.Sub(points[0].Timestamp) > gapDuration {
			a := models.Anomaly{
				Type:      models.AnomalyGap,
				Timestamp: points[1].Timestamp,
				Details:   fmt.Sprintf("gap of %.1f minutes between session start and first meter reading", points[1].Timestamp.Sub(points[0].Timestamp).Minutes()),
			}
			anomalies = append(anomalies, a)
			firstFault = minNonNeg(firstFault, 1)
		}
	}

	for i := 1; i < len(points); i++ {
		if i >= 2 {
			gap := points[i].Timestamp.Sub(points[i-1].Timestamp)
			if gap > gapDuration {
				a := models.Anomaly{
					Type:      models.AnomalyGap,
					Timestamp: points[i].Timestamp,
					Details:   fmt.Sprintf("gap of %.1f minutes between meter readings", gap.Minutes()),
				}
				anomalies = append(anomalies, a)
				firstFault = minNonNeg(firstFault, i)
			}
		}

		if points[i].ValueWh < points[i-1].ValueWh {
			v := points[i].ValueWh
			a := models.Anomaly{
				Type:      models.AnomalyDecreasing,
				Timestamp: points[i].Timestamp,
				Details:   fmt.Sprintf("reading %.4f Wh is less than previous %.4f Wh", points[i].ValueWh, points[i-1].ValueWh),
				ReadingWh: &v,
			}
			anomalies = append(anomalies, a)
			firstFault = minNonNeg(firstFault, i)
		}

		if i >= 6 {
			curDelta := points[i].ValueWh - points[i-1].ValueWh
			var sum float64
			for k := 0; k < 5; k++ {
				idx := i - 1 - k
				sum += points[idx].ValueWh - points[idx-1].ValueWh
			}
			avg := sum / 5
			if avg > 0 && curDelta > 3*avg {
				a := models.Anomaly{
					Type:      models.AnomalySpike,
					Timestamp: points[i].Timestamp,
					Details:   fmt.Sprintf("delta %.4f Wh exceeds 3x average prior delta %.4f Wh", curDelta, avg),
				}
				anomalies = append(anomalies, a)
				firstFault = minNonNeg(firstFault, i)
			}
		}
	}

	if firstFault < 0 {
		return anomalies, -1
	}
	return anomalies, firstFault
}

func minNonNeg(current, candidate int) int {
	if current < 0 {
		return candidate
	}
	if candidate < current {
		return candidate
	}
	return current
}

func exclusiveCutoff(firstAnomalyIdx int, numPoints int) int {
	if firstAnomalyIdx < 0 {
		return numPoints
	}
	return firstAnomalyIdx
}
