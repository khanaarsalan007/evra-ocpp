package api

import (
	"net/http"
)

func NewRouter(h *Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /sessions", h.ListSessions)
	mux.HandleFunc("GET /sessions/{id}", h.GetSession)
	mux.HandleFunc("GET /sessions/{id}/billing", h.GetBilling)
	mux.HandleFunc("GET /chargers/{id}/status", h.GetChargerStatus)
	mux.HandleFunc("POST /ocpp/{charger_id}", h.HandleOCPP)

	stack := LogRequests(JSONContentType(mux))
	return stack
}
