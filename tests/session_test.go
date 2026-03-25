package tests

import (
	"testing"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/session"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
	"github.com/stretchr/testify/require"
)

func tParse(t *testing.T, s string) time.Time {
	t.Helper()
	x, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return x.UTC()
}

func TestHappyPath(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-happy-1"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)

	vals := []float64{1010, 1020, 1030, 1040, 1050}
	for i, v := range vals {
		require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
			Action:        models.MsgMeterValues,
			TransactionID: txn,
			MeterValues: []models.MeterValueEntry{
				{Timestamp: base.Add(time.Duration(i+1) * time.Minute), ValueWh: v},
			},
		}))
	}

	sess, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     1050,
		Timestamp:     base.Add(10 * time.Minute),
	})
	require.NoError(t, err)
	require.Equal(t, models.StateCompleted, sess.State)
	require.NotNil(t, sess.TotalEnergyWh)
	require.InDelta(t, 50.0, *sess.TotalEnergyWh, 0.01)
}

func TestDuplicateStart(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-dup-1"
	s1, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    100,
		Timestamp:     base,
	})
	require.NoError(t, err)
	s2, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    999,
		Timestamp:     base,
	})
	require.NoError(t, err)
	require.Equal(t, s1.ID, s2.ID)
	require.Equal(t, 100.0, s2.StartMeterWh)
	list := st.ListSessions()
	require.Len(t, list, 1)
}

func TestOfflineReplay(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-offline-1"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)

	_, err = svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     1000,
		Timestamp:     base.Add(5 * time.Minute),
	})
	require.NoError(t, err)

	for i, v := range []float64{1020, 1040, 1060} {
		require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
			Action:        models.MsgMeterValues,
			TransactionID: txn,
			MeterValues: []models.MeterValueEntry{
				{Timestamp: base.Add(time.Duration(10+i) * time.Minute), ValueWh: v},
			},
		}))
	}

	sess, _ := st.SessionByTransactionID(txn)
	require.NotNil(t, sess)
	sess.Lock()
	state := sess.State
	energy := *sess.TotalEnergyWh
	sess.Unlock()
	require.Equal(t, models.StateCompleted, state)
	require.InDelta(t, 60.0, energy, 0.01)
}

func TestOutOfOrderReadings(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-ooo-1"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    100,
		Timestamp:     base,
	})
	require.NoError(t, err)

	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(3 * time.Minute), ValueWh: 130},
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 110},
			{Timestamp: base.Add(2 * time.Minute), ValueWh: 120},
		},
	}))

	sess, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     130,
		Timestamp:     base.Add(4 * time.Minute),
	})
	require.NoError(t, err)
	require.InDelta(t, 30.0, *sess.TotalEnergyWh, 0.01)
}

func TestDecreasingMeter(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-dec-1"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    100,
		Timestamp:     base,
	})
	require.NoError(t, err)

	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 120},
			{Timestamp: base.Add(2 * time.Minute), ValueWh: 90},
		},
	}))

	sess, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     90,
		Timestamp:     base.Add(3 * time.Minute),
	})
	require.NoError(t, err)
	require.Equal(t, models.StateFaulted, sess.State)
	require.NotEmpty(t, sess.Anomalies)
	require.InDelta(t, 20.0, *sess.TotalEnergyWh, 0.01)
}

func TestSpikeDetection(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-spike-1"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    100,
		Timestamp:     base,
	})
	require.NoError(t, err)

	vals := []float64{110, 120, 130, 140, 150}
	for i, v := range vals {
		require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
			Action:        models.MsgMeterValues,
			TransactionID: txn,
			MeterValues: []models.MeterValueEntry{
				{Timestamp: base.Add(time.Duration(i+1) * time.Minute), ValueWh: v},
			},
		}))
	}
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(10 * time.Minute), ValueWh: 450},
		},
	}))

	sess, _ := st.SessionByTransactionID(txn)
	require.NotNil(t, sess)
	sess.Lock()
	stFault := sess.State
	energy := *sess.TotalEnergyWh
	hasSpike := false
	for _, a := range sess.Anomalies {
		if a.Type == models.AnomalySpike {
			hasSpike = true
		}
	}
	sess.Unlock()
	require.Equal(t, models.StateFaulted, stFault)
	require.True(t, hasSpike)
	require.InDelta(t, 50.0, energy, 0.01)
}

func TestStopWithoutStart(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	_, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: "unknown-txn",
		MeterStop:     0,
		Timestamp:     time.Now().UTC(),
	})
	require.Error(t, err)
	require.Empty(t, st.ListSessions())
}

func TestDuplicateStopIdempotent(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-dup-stop"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 1050},
		},
	}))

	s1, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     1050,
		Timestamp:     base.Add(5 * time.Minute),
	})
	require.NoError(t, err)
	e1 := *s1.TotalEnergyWh

	s2, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     9999,
		Timestamp:     base.Add(99 * time.Minute),
	})
	require.NoError(t, err)
	require.Equal(t, models.StateCompleted, s2.State)
	require.InDelta(t, e1, *s2.TotalEnergyWh, 0.0001)
	require.Equal(t, s1.ID, s2.ID)
}

func TestDuplicateMeterValuesDedupe(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-dedupe-mv"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)

	ts := base.Add(2 * time.Minute)
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: ts, ValueWh: 1020},
			{Timestamp: ts, ValueWh: 1020},
		},
	}))
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: ts, ValueWh: 1020},
		},
	}))

	sess, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     1020,
		Timestamp:     base.Add(10 * time.Minute),
	})
	require.NoError(t, err)
	require.InDelta(t, 20.0, *sess.TotalEnergyWh, 0.01)
}

func TestChargerMismatchRejected(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-charger-match"
	_, err := svc.HandleStartTransaction("charger-a", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    100,
		Timestamp:     base,
	})
	require.NoError(t, err)

	err = svc.HandleMeterValues("charger-b", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 110},
		},
	})
	require.Error(t, err)

	_, err = svc.HandleStopTransaction("charger-b", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     110,
		Timestamp:     base.Add(2 * time.Minute),
	})
	require.Error(t, err)

	require.NoError(t, svc.HandleMeterValues("charger-a", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 110},
		},
	}))
}

func TestGapBetweenMeterReadingsFaults(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-gap"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1 * time.Minute), ValueWh: 1010},
		},
	}))
	require.NoError(t, svc.HandleMeterValues("c1", models.OCPPMessage{
		Action:        models.MsgMeterValues,
		TransactionID: txn,
		MeterValues: []models.MeterValueEntry{
			{Timestamp: base.Add(1*time.Minute + 20*time.Minute), ValueWh: 1020},
		},
	}))

	sess, _ := st.SessionByTransactionID(txn)
	require.NotNil(t, sess)
	sess.Lock()
	stFault := sess.State
	hasGap := false
	for _, a := range sess.Anomalies {
		if a.Type == models.AnomalyGap {
			hasGap = true
		}
	}
	sess.Unlock()
	require.Equal(t, models.StateFaulted, stFault)
	require.True(t, hasGap)
}

func TestTotalEnergyNeverNegative(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	base := tParse(t, "2025-01-01T10:00:00Z")
	txn := "txn-nonneg"
	_, err := svc.HandleStartTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStartTransaction,
		TransactionID: txn,
		ConnectorID:   1,
		MeterStart:    1000,
		Timestamp:     base,
	})
	require.NoError(t, err)
	sess, err := svc.HandleStopTransaction("c1", models.OCPPMessage{
		Action:        models.MsgStopTransaction,
		TransactionID: txn,
		MeterStop:     1000,
		Timestamp:     base.Add(1 * time.Minute),
	})
	require.NoError(t, err)
	require.NotNil(t, sess.TotalEnergyWh)
	require.GreaterOrEqual(t, *sess.TotalEnergyWh, 0.0)
}
