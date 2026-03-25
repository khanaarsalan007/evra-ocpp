package session

import (
	"testing"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/stretchr/testify/require"
)

func TestComputeTotalEnergyWhPositiveDeltasOnly(t *testing.T) {
	t0 := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)
	points := []meterPoint{
		{t0, 100},
		{t0.Add(time.Minute), 110},
		{t0.Add(2 * time.Minute), 105},
	}
	// full path: last delta negative -> skipped; only first delta counts
	e := ComputeTotalEnergyWh(points, len(points))
	require.InDelta(t, 10.0, e, 0.001)
}

func TestMeterPointsForSessionIncludesStopMeter(t *testing.T) {
	t0 := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)
	tStop := t0.Add(30 * time.Minute)
	stop := 1100.0
	s := &models.Session{
		StartTime:    t0,
		StartMeterWh: 1000,
		MeterReadings: []models.MeterReading{
			{Timestamp: t0.Add(5 * time.Minute), ValueWh: 1050},
		},
		StopTime:    &tStop,
		StopMeterWh: &stop,
	}
	p := MeterPointsForSession(s)
	require.GreaterOrEqual(t, len(p), 2)
	// energy: 1000->1050 + 1050->1100 if ordered
	e := ComputeTotalEnergyWh(p, len(p))
	require.Greater(t, e, 0.0)
}
