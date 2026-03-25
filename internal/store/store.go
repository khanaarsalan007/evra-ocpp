package store

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
)

type Store struct {
	sessionsMu sync.RWMutex
	sessions   map[string]*models.Session

	chargersMu sync.RWMutex
	chargers   map[string]*models.Charger

	txIndexMu sync.RWMutex
	txIndex   map[string]string

	connectorMu sync.Mutex
	connectors  map[string]string
}

func New() *Store {
	return &Store{
		sessions:   make(map[string]*models.Session),
		chargers:   make(map[string]*models.Charger),
		txIndex:    make(map[string]string),
		connectors: make(map[string]string),
	}
}

func connectorKey(chargerID string, connectorID int) string {
	return chargerID + "|" + strconv.Itoa(connectorID)
}

func (st *Store) PutSession(s *models.Session) {
	st.sessionsMu.Lock()
	defer st.sessionsMu.Unlock()
	st.sessions[s.ID] = s
}

func (st *Store) GetSessionByID(id string) (*models.Session, bool) {
	st.sessionsMu.RLock()
	defer st.sessionsMu.RUnlock()
	s, ok := st.sessions[id]
	return s, ok
}

func (st *Store) SessionByTransactionID(txnID string) (*models.Session, bool) {
	st.txIndexMu.RLock()
	sid, ok := st.txIndex[txnID]
	st.txIndexMu.RUnlock()
	if !ok {
		return nil, false
	}
	return st.GetSessionByID(sid)
}

func (st *Store) RegisterTransaction(txnID, sessionID string) {
	st.txIndexMu.Lock()
	defer st.txIndexMu.Unlock()
	st.txIndex[txnID] = sessionID
}

func (st *Store) HasTransaction(txnID string) (sessionID string, ok bool) {
	st.txIndexMu.RLock()
	defer st.txIndexMu.RUnlock()
	sid, ok := st.txIndex[txnID]
	return sid, ok
}

func (st *Store) ReserveConnector(chargerID string, connectorID int, sessionID string) error {
	st.connectorMu.Lock()
	defer st.connectorMu.Unlock()
	key := connectorKey(chargerID, connectorID)
	if existing, taken := st.connectors[key]; taken && existing != sessionID {
		return fmt.Errorf("connector %s:%d already has active session %s", chargerID, connectorID, existing)
	}
	st.connectors[key] = sessionID
	return nil
}

func (st *Store) ReleaseConnector(chargerID string, connectorID int, sessionID string) {
	st.connectorMu.Lock()
	defer st.connectorMu.Unlock()
	key := connectorKey(chargerID, connectorID)
	if st.connectors[key] == sessionID {
		delete(st.connectors, key)
	}
}

func (st *Store) ListSessions() []*models.Session {
	st.sessionsMu.RLock()
	defer st.sessionsMu.RUnlock()
	out := make([]*models.Session, 0, len(st.sessions))
	for _, s := range st.sessions {
		out = append(out, s)
	}
	return out
}

func (st *Store) GetOrCreateCharger(chargerID string) *models.Charger {
	st.chargersMu.Lock()
	defer st.chargersMu.Unlock()
	if c, ok := st.chargers[chargerID]; ok {
		return c
	}
	c := &models.Charger{ID: chargerID}
	st.chargers[chargerID] = c
	return c
}

func (st *Store) GetCharger(chargerID string) (*models.Charger, bool) {
	st.chargersMu.RLock()
	defer st.chargersMu.RUnlock()
	c, ok := st.chargers[chargerID]
	return c, ok
}
