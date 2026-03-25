package session

import (
	"fmt"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
)

func CanTransitionTo(s *models.Session, next models.SessionState) bool {
	switch s.State {
	case models.StatePending:
		return next == models.StateActive
	case models.StateActive:
		return next == models.StateActive || next == models.StateCompleted || next == models.StateFaulted
	case models.StateCompleted, models.StateFaulted:
		return false
	default:
		return false
	}
}

func TransitionTo(s *models.Session, next models.SessionState) error {
	if !CanTransitionTo(s, next) {
		return fmt.Errorf("invalid transition from %s to %s", s.State, next)
	}
	s.State = next
	return nil
}
