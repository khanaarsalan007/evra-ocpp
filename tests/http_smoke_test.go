package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/khanaarsalan007/evra-ocpp/internal/api"
	"github.com/khanaarsalan007/evra-ocpp/internal/models"
	"github.com/khanaarsalan007/evra-ocpp/internal/session"
	"github.com/khanaarsalan007/evra-ocpp/internal/store"
	"github.com/stretchr/testify/require"
)

func TestHTTPPostStartTransactionPathValue(t *testing.T) {
	st := store.New()
	svc := session.NewService(st)
	h := &api.Handlers{Sessions: svc}
	srv := api.NewRouter(h)

	body := map[string]any{
		"action":        string(models.MsgStartTransaction),
		"transactionId": "http-txn-1",
		"connectorId":   1,
		"meterStart":    1000.0,
		"timestamp":     "2025-01-01T10:00:00Z",
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/ocpp/charger-http", bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var got map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, "http-txn-1", got["transactionId"])
	require.NotEmpty(t, got["id"])
}
