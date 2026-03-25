package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/session"
)

type Handlers struct {
	Sessions *session.Service
}

func (h *Handlers) HandleOCPP(w http.ResponseWriter, r *http.Request) {
	chargerID := r.PathValue("charger_id")
	if chargerID == "" {
		http.Error(w, `{"error":"charger_id required"}`, http.StatusBadRequest)
		return
	}
	var msg models.OCPPMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	switch msg.Action {
	case models.MsgStartTransaction:
		sess, err := h.Sessions.HandleStartTransaction(chargerID, msg)
		if err != nil {
			writeOCPPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snapshotSession(sess))
	case models.MsgMeterValues:
		if err := h.Sessions.HandleMeterValues(chargerID, msg); err != nil {
			writeOCPPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case models.MsgStopTransaction:
		sess, err := h.Sessions.HandleStopTransaction(chargerID, msg)
		if err != nil {
			writeOCPPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snapshotSession(sess))
	case models.MsgHeartbeat:
		if err := h.Sessions.HandleHeartbeat(chargerID, msg); err != nil {
			writeOCPPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		http.Error(w, `{"error":"unknown action"}`, http.StatusBadRequest)
	}
}

func writeOCPPError(w http.ResponseWriter, err error) {
	msg := err.Error()
	code := http.StatusBadRequest
	if strings.Contains(msg, "already has active session") {
		code = http.StatusConflict
	}
	writeJSON(w, code, map[string]string{"error": msg})
}

func (h *Handlers) ListSessions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := models.SessionFilter{ChargerID: q.Get("charger_id")}
	if s := q.Get("state"); s != "" {
		filter.State = models.SessionState(s)
	}
	if v := q.Get("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			http.Error(w, `{"error":"invalid from"}`, http.StatusBadRequest)
			return
		}
		filter.From = &t
	}
	if v := q.Get("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			http.Error(w, `{"error":"invalid to"}`, http.StatusBadRequest)
			return
		}
		filter.To = &t
	}
	list, err := h.Sessions.ListSessions(filter)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	out := make([]sessionListItem, 0, len(list))
	for _, s := range list {
		out = append(out, sessionListView(s))
	}
	writeJSON(w, http.StatusOK, out)
}

type sessionListItem struct {
	ID            string              `json:"id"`
	TransactionID string              `json:"transactionId"`
	ChargerID     string              `json:"chargerId"`
	ConnectorID   int                 `json:"connectorId"`
	State         models.SessionState `json:"state"`
	StartTime     time.Time           `json:"startTime"`
	StopTime      *time.Time          `json:"stopTime,omitempty"`
	TotalEnergyWh *float64            `json:"totalEnergyWh,omitempty"`
}

func sessionListView(s *models.Session) sessionListItem {
	s.Lock()
	defer s.Unlock()
	return sessionListItem{
		ID:            s.ID,
		TransactionID: s.TransactionID,
		ChargerID:     s.ChargerID,
		ConnectorID:   s.ConnectorID,
		State:         s.State,
		StartTime:     s.StartTime,
		StopTime:      s.StopTime,
		TotalEnergyWh: s.TotalEnergyWh,
	}
}

func (h *Handlers) GetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := h.Sessions.GetSession(id)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, snapshotSession(sess))
}

func (h *Handlers) GetChargerStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	st, err := h.Sessions.GetChargerStatus(id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *Handlers) GetBilling(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, err := h.Sessions.GetBilling(id)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, br)
}

type sessionSnapshot struct {
	ID            string                `json:"id"`
	TransactionID string                `json:"transactionId"`
	ChargerID     string                `json:"chargerId"`
	ConnectorID   int                   `json:"connectorId"`
	RFIDTag       string                `json:"rfidTag"`
	State         models.SessionState   `json:"state"`
	StartTime     time.Time             `json:"startTime"`
	StopTime      *time.Time            `json:"stopTime,omitempty"`
	StartMeterWh  float64               `json:"startMeterWh"`
	StopMeterWh   *float64              `json:"stopMeterWh,omitempty"`
	TotalEnergyWh *float64              `json:"totalEnergyWh,omitempty"`
	MeterReadings []models.MeterReading `json:"meterReadings"`
	Anomalies     []models.Anomaly      `json:"anomalies"`
}

func snapshotSession(s *models.Session) sessionSnapshot {
	s.Lock()
	defer s.Unlock()
	return sessionSnapshot{
		ID:            s.ID,
		TransactionID: s.TransactionID,
		ChargerID:     s.ChargerID,
		ConnectorID:   s.ConnectorID,
		RFIDTag:       s.RFIDTag,
		State:         s.State,
		StartTime:     s.StartTime,
		StopTime:      s.StopTime,
		StartMeterWh:  s.StartMeterWh,
		StopMeterWh:   s.StopMeterWh,
		TotalEnergyWh: s.TotalEnergyWh,
		MeterReadings: append([]models.MeterReading(nil), s.MeterReadings...),
		Anomalies:     append([]models.Anomaly(nil), s.Anomalies...),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
