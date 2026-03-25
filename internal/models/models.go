package models

import (
	"sync"
	"time"
)

type SessionState string

const (
	StatePending   SessionState = "PENDING"
	StateActive    SessionState = "ACTIVE"
	StateCompleted SessionState = "COMPLETED"
	StateFaulted   SessionState = "FAULTED"
)

type Session struct {
	ID            string       `json:"id"`
	TransactionID string       `json:"transactionId"`
	ChargerID     string       `json:"chargerId"`
	ConnectorID   int          `json:"connectorId"`
	RFIDTag       string       `json:"rfidTag"`
	State         SessionState `json:"state"`
	StartTime     time.Time    `json:"startTime"`
	StopTime      *time.Time   `json:"stopTime,omitempty"`
	StartMeterWh  float64      `json:"startMeterWh"`
	StopMeterWh   *float64     `json:"stopMeterWh,omitempty"`
	MeterReadings []MeterReading `json:"meterReadings"`
	Anomalies     []Anomaly      `json:"anomalies"`
	TotalEnergyWh *float64 `json:"totalEnergyWh,omitempty"`

	mu sync.Mutex `json:"-"`
}

func (s *Session) Lock()   { s.mu.Lock() }
func (s *Session) Unlock() { s.mu.Unlock() }

type MeterReading struct {
	Timestamp time.Time `json:"timestamp"`
	ValueWh   float64   `json:"valueWh"`
}

type AnomalyType string

const (
	AnomalyDecreasing AnomalyType = "DECREASING_METER"
	AnomalySpike      AnomalyType = "SPIKE"
	AnomalyGap        AnomalyType = "GAP"
)

type Anomaly struct {
	Type      AnomalyType `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Details   string      `json:"details"`
	ReadingWh *float64    `json:"readingWh,omitempty"`
}

type Charger struct {
	ID              string
	LastSeenAt      time.Time
	ActiveSessionID *string
	mu              sync.Mutex
}

func (c *Charger) Lock()   { c.mu.Lock() }
func (c *Charger) Unlock() { c.mu.Unlock() }

type OCPPMessageType string

const (
	MsgStartTransaction OCPPMessageType = "StartTransaction"
	MsgMeterValues      OCPPMessageType = "MeterValues"
	MsgStopTransaction  OCPPMessageType = "StopTransaction"
	MsgHeartbeat        OCPPMessageType = "Heartbeat"
)

type OCPPMessage struct {
	Action        OCPPMessageType `json:"action"`
	TransactionID string            `json:"transactionId"`
	ConnectorID   int               `json:"connectorId"`
	RFIDTag       string            `json:"idTag"`
	MeterStart    float64           `json:"meterStart"`
	MeterStop     float64           `json:"meterStop"`
	Timestamp     time.Time         `json:"timestamp"`
	MeterValues   []MeterValueEntry `json:"meterValues"`
}

type MeterValueEntry struct {
	Timestamp time.Time `json:"timestamp"`
	ValueWh   float64   `json:"valueWh"`
}

type SessionFilter struct {
	ChargerID string
	State     SessionState
	From      *time.Time
	To        *time.Time
}

type BillingResult struct {
	SessionID     string       `json:"sessionId"`
	TransactionID string       `json:"transactionId"`
	ChargerID     string       `json:"chargerId"`
	State         SessionState `json:"state"`
	StartTime     time.Time    `json:"startTime"`
	StopTime      *time.Time   `json:"stopTime,omitempty"`
	TotalEnergyWh float64      `json:"totalEnergyWh"`
	HasAnomalies  bool         `json:"hasAnomalies"`
	Anomalies     []Anomaly    `json:"anomalies"`
	ReadingsUsed  int          `json:"readingsUsed"`
	ReadingsTotal int          `json:"readingsTotal"`
}

type ChargerStatus struct {
	ChargerID       string  `json:"chargerId"`
	Online          bool    `json:"online"`
	LastSeenAt      time.Time `json:"lastSeenAt"`
	ActiveSessionID *string `json:"activeSessionId,omitempty"`
}
