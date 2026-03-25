package charger

import (
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
)

// Service exposes charger status derived from the store (heartbeat + active session).
type Service struct {
	store *store.Store
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Status returns online/offline and active session for a charger.
// Online is true when LastSeenAt is within 5 minutes.
func (s *Service) Status(chargerID string) (*models.ChargerStatus, error) {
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
