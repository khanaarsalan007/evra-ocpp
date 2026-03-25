package session

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
	"github.com/khanaarsalan007/evra-ocpp/internal/uuid"
)

type Service struct {
	store   *store.Store
	startMu sync.Mutex
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) HandleStartTransaction(chargerID string, msg models.OCPPMessage) (*models.Session, error) {
	if msg.TransactionID == "" {
		return nil, fmt.Errorf("transactionId is required")
	}

	s.startMu.Lock()
	defer s.startMu.Unlock()

	if sid, ok := s.store.HasTransaction(msg.TransactionID); ok {
		sess, found := s.store.GetSessionByID(sid)
		if !found {
			return nil, fmt.Errorf("session index inconsistent for transaction %s", msg.TransactionID)
		}
		return sess, nil
	}

	sessionID := uuid.New()
	if err := s.store.ReserveConnector(chargerID, msg.ConnectorID, sessionID); err != nil {
		return nil, err
	}

	now := msg.Timestamp
	if now.IsZero() {
		now = time.Now().UTC()
	}

	sess := &models.Session{
		ID:            sessionID,
		TransactionID: msg.TransactionID,
		ChargerID:     chargerID,
		ConnectorID:   msg.ConnectorID,
		RFIDTag:       msg.RFIDTag,
		State:         models.StateActive,
		StartTime:     now,
		StartMeterWh:  msg.MeterStart,
		MeterReadings: nil,
	}
	s.store.PutSession(sess)
	s.store.RegisterTransaction(msg.TransactionID, sessionID)

	ch := s.store.GetOrCreateCharger(chargerID)
	ch.Lock()
	ch.ActiveSessionID = &sessionID
	ch.Unlock()

	return sess, nil
}

func (s *Service) HandleMeterValues(chargerID string, msg models.OCPPMessage) error {
	if msg.TransactionID == "" {
		return fmt.Errorf("transactionId is required")
	}
	sess, ok := s.store.SessionByTransactionID(msg.TransactionID)
	if !ok {
		return fmt.Errorf("no session found for transactionId %s", msg.TransactionID)
	}
	if sess.ChargerID != chargerID {
		return fmt.Errorf("transactionId %s is not associated with charger %s", msg.TransactionID, chargerID)
	}

	sess.Lock()
	defer sess.Unlock()

	if sess.State == models.StateFaulted {
		return nil
	}

	if sess.State == models.StateActive || sess.State == models.StateCompleted {
		for _, e := range msg.MeterValues {
			sess.MeterReadings = append(sess.MeterReadings, models.MeterReading{
				Timestamp: e.Timestamp,
				ValueWh:   e.ValueWh,
			})
		}
		sess.MeterReadings = SortDedupeReadings(sess.MeterReadings)
	}

	switch sess.State {
	case models.StateActive:
		RecomputeMeterOutcome(sess)
		if len(sess.Anomalies) > 0 {
			_ = TransitionTo(sess, models.StateFaulted)
			s.clearChargerActiveIfMatch(sess)
			s.store.ReleaseConnector(sess.ChargerID, sess.ConnectorID, sess.ID)
		}
	case models.StateCompleted:
		RecomputeMeterOutcome(sess)
	}

	return nil
}

func (s *Service) HandleStopTransaction(chargerID string, msg models.OCPPMessage) (*models.Session, error) {
	if msg.TransactionID == "" {
		return nil, fmt.Errorf("transactionId is required")
	}
	sess, ok := s.store.SessionByTransactionID(msg.TransactionID)
	if !ok {
		return nil, fmt.Errorf("no session found for transactionId %s", msg.TransactionID)
	}
	if sess.ChargerID != chargerID {
		return nil, fmt.Errorf("transactionId %s is not associated with charger %s", msg.TransactionID, chargerID)
	}

	sess.Lock()
	defer sess.Unlock()

	if sess.State == models.StateCompleted || sess.State == models.StateFaulted {
		return sess, nil
	}

	for _, e := range msg.MeterValues {
		sess.MeterReadings = append(sess.MeterReadings, models.MeterReading{
			Timestamp: e.Timestamp,
			ValueWh:   e.ValueWh,
		})
	}
	sess.MeterReadings = SortDedupeReadings(sess.MeterReadings)

	ts := msg.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	sess.StopTime = &ts
	stopWh := msg.MeterStop
	sess.StopMeterWh = &stopWh

	RecomputeMeterOutcome(sess)

	if len(sess.Anomalies) > 0 {
		_ = TransitionTo(sess, models.StateFaulted)
	} else {
		_ = TransitionTo(sess, models.StateCompleted)
	}

	s.clearChargerActiveIfMatch(sess)
	s.store.ReleaseConnector(sess.ChargerID, sess.ConnectorID, sess.ID)

	return sess, nil
}

func (s *Service) clearChargerActiveIfMatch(sess *models.Session) {
	ch, ok := s.store.GetCharger(sess.ChargerID)
	if !ok {
		return
	}
	ch.Lock()
	if ch.ActiveSessionID != nil && *ch.ActiveSessionID == sess.ID {
		ch.ActiveSessionID = nil
	}
	ch.Unlock()
}

func (s *Service) HandleHeartbeat(chargerID string, _ models.OCPPMessage) error {
	ch := s.store.GetOrCreateCharger(chargerID)
	ch.Lock()
	ch.LastSeenAt = time.Now().UTC()
	ch.Unlock()
	return nil
}

func (s *Service) GetSession(id string) (*models.Session, error) {
	sess, ok := s.store.GetSessionByID(id)
	if !ok {
		return nil, fmt.Errorf("session %s not found", id)
	}
	return sess, nil
}

func (s *Service) ListSessions(filter models.SessionFilter) ([]*models.Session, error) {
	all := s.store.ListSessions()
	out := make([]*models.Session, 0, len(all))
	for _, sess := range all {
		sess.Lock()
		match := true
		if filter.ChargerID != "" && sess.ChargerID != filter.ChargerID {
			match = false
		}
		if filter.State != "" && sess.State != filter.State {
			match = false
		}
		if filter.From != nil && sess.StartTime.Before(*filter.From) {
			match = false
		}
		if filter.To != nil && sess.StartTime.After(*filter.To) {
			match = false
		}
		sess.Unlock()
		if match {
			out = append(out, sess)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ti, tj := out[i].StartTime, out[j].StartTime
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *Service) GetBilling(sessionID string) (*models.BillingResult, error) {
	sess, err := s.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	sess.Lock()
	defer sess.Unlock()
	br := BuildBillingResult(sess)
	return &br, nil
}

func (s *Service) GetChargerStatus(chargerID string) (*models.ChargerStatus, error) {
	ch, ok := s.store.GetCharger(chargerID)
	if !ok {
		return &models.ChargerStatus{
			ChargerID: chargerID,
			Online:    false,
		}, nil
	}
	ch.Lock()
	defer ch.Unlock()
	online := time.Since(ch.LastSeenAt) <= 5*time.Minute
	var active *string
	if ch.ActiveSessionID != nil {
		v := *ch.ActiveSessionID
		active = &v
	}
	return &models.ChargerStatus{
		ChargerID:       chargerID,
		Online:          online,
		LastSeenAt:      ch.LastSeenAt,
		ActiveSessionID: active,
	}, nil
}
