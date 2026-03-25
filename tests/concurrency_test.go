package tests

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/session"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
	"github.com/stretchr/testify/require"
)

func TestConcurrentChargers100(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	var wg sync.WaitGroup
	n := 100
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cid := fmt.Sprintf("charger-%d", i)
			txn := fmt.Sprintf("transaction-%d", i)
			base := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Millisecond)
			_, err := svc.HandleStartTransaction(cid, models.OCPPMessage{
				Action:        models.MsgStartTransaction,
				TransactionID: txn,
				ConnectorID:   1,
				MeterStart:    1000,
				Timestamp:     base,
			})
			require.NoError(t, err)
			for j := 1; j <= 10; j++ {
				require.NoError(t, svc.HandleMeterValues(cid, models.OCPPMessage{
					Action:        models.MsgMeterValues,
					TransactionID: txn,
					MeterValues: []models.MeterValueEntry{
						{Timestamp: base.Add(time.Duration(j) * time.Second), ValueWh: 1000 + float64(j)*10},
					},
				}))
			}
			sess, err := svc.HandleStopTransaction(cid, models.OCPPMessage{
				Action:        models.MsgStopTransaction,
				TransactionID: txn,
				MeterStop:     1100,
				Timestamp:     base.Add(30 * time.Second),
			})
			require.NoError(t, err)
			require.Equal(t, cid, sess.ChargerID)
			require.Equal(t, txn, sess.TransactionID)
			require.InDelta(t, 100.0, *sess.TotalEnergyWh, 0.01)
		}(i)
	}
	wg.Wait()
	all := st.ListSessions()
	require.Len(t, all, n)
	byCharger := make(map[string]int)
	for _, s := range all {
		s.Lock()
		byCharger[s.ChargerID]++
		suffix := s.ChargerID[len("charger-"):]
		require.Equal(t, fmt.Sprintf("transaction-%s", suffix), s.TransactionID)
		s.Unlock()
	}
	require.Len(t, byCharger, n)
}
