# EVRA OCPP Session Integrity Service — HTTP API

Base URL: `http://localhost:8080` (override with `PORT`).

All JSON responses use `Content-Type: application/json; charset=utf-8`. Times are RFC3339 (e.g. `2025-01-15T10:00:00Z`).

---

## POST `/ocpp/{charger_id}`

Submit a simplified OCPP-style message. The path parameter identifies the charger; the body selects the operation via `action`.

**Binding:** For `MeterValues` and `StopTransaction`, the `charger_id` in the path **must** match the charger that started the session (`transactionId`). Otherwise the request fails with `400` and an error message. This prevents cross-charger injection when a `transactionId` is known.

### Path parameters

| Name | Description |
|------|-------------|
| `charger_id` | Charger identifier (URL path segment). |

### Request body (JSON)

Common fields:

| Field | Type | Description |
|-------|------|-------------|
| `action` | string | **Required.** One of: `StartTransaction`, `MeterValues`, `StopTransaction`, `Heartbeat`. |
| `transactionId` | string | Required for Start, MeterValues, Stop. |
| `connectorId` | number | Used on StartTransaction. |
| `idTag` | string | RFID / id tag on StartTransaction. |
| `meterStart` | number | Start meter (Wh) on StartTransaction. |
| `meterStop` | number | Stop meter (Wh) on StopTransaction. |
| `timestamp` | string | RFC3339 time (defaults to server time if zero on Start). |
| `meterValues` | array | See below. |

Each element of `meterValues`:

| Field | Type | Description |
|-------|------|-------------|
| `timestamp` | string | RFC3339 |
| `valueWh` | number | Energy register (Wh) |

### Actions

#### StartTransaction

Creates an **ACTIVE** session (idempotent on `transactionId`). Returns the session object.

Example:

```json
{
  "action": "StartTransaction",
  "transactionId": "txn-001",
  "connectorId": 1,
  "idTag": "RFID-ABC123",
  "meterStart": 1000.0,
  "timestamp": "2025-01-15T10:00:00Z"
}
```

#### MeterValues

Appends readings for `transactionId`, sorts and deduplicates by `(timestamp, valueWh)`. Returns `{ "status": "ok" }`.

```json
{
  "action": "MeterValues",
  "transactionId": "txn-001",
  "meterValues": [
    { "timestamp": "2025-01-15T10:01:00Z", "valueWh": 1010.0 },
    { "timestamp": "2025-01-15T10:02:00Z", "valueWh": 1020.0 }
  ]
}
```

#### StopTransaction

Closes the session, applies any `meterValues` in the payload, computes billing, sets **COMPLETED** or **FAULTED**. Returns the session object.

```json
{
  "action": "StopTransaction",
  "transactionId": "txn-001",
  "meterStop": 1050.0,
  "timestamp": "2025-01-15T10:30:00Z",
  "meterValues": []
}
```

#### Heartbeat

Updates charger last-seen time. No session fields required.

```json
{
  "action": "Heartbeat",
  "transactionId": "",
  "timestamp": "2025-01-15T10:00:00Z"
}
```

### Responses

| HTTP | Meaning |
|------|---------|
| 200 | Success |
| 400 | Invalid JSON, unknown `action`, missing session for `transactionId`, validation error |
| 409 | Connector already has an active session (another transaction on same charger + connector) |

Error body shape:

```json
{ "error": "message" }
```

---

## GET `/sessions`

List sessions.

### Query parameters (all optional)

| Name | Description |
|------|-------------|
| `charger_id` | Filter by charger |
| `state` | `PENDING`, `ACTIVE`, `COMPLETED`, `FAULTED` |
| `from` | RFC3339 — include sessions with `startTime` ≥ `from` |
| `to` | RFC3339 — include sessions with `startTime` ≤ `to` |

### Response

Array of objects:

```json
[
  {
    "id": "uuid",
    "transactionId": "txn-001",
    "chargerId": "charger-01",
    "connectorId": 1,
    "state": "COMPLETED",
    "startTime": "2025-01-15T10:00:00Z",
    "stopTime": "2025-01-15T10:30:00Z",
    "totalEnergyWh": 50.0
  }
]
```

---

## GET `/sessions/{id}`

Full session detail: meter readings and anomalies.

### Response (200)

```json
{
  "id": "uuid",
  "transactionId": "txn-001",
  "chargerId": "charger-01",
  "connectorId": 1,
  "rfidTag": "RFID-ABC123",
  "state": "FAULTED",
  "startTime": "2025-01-15T10:00:00Z",
  "stopTime": "2025-01-15T10:30:00Z",
  "startMeterWh": 1000.0,
  "stopMeterWh": 1050.0,
  "totalEnergyWh": 30.0,
  "meterReadings": [
    { "timestamp": "2025-01-15T10:01:00Z", "valueWh": 1020.0 }
  ],
  "anomalies": [
    {
      "type": "DECREASING_METER",
      "timestamp": "2025-01-15T10:02:00Z",
      "details": "reading ...",
      "readingWh": 980.0
    }
  ]
}
```

| HTTP | Meaning |
|------|---------|
| 404 | Session not found |

---

## GET `/sessions/{id}/billing`

Billing-oriented summary (recomputed from stored readings + stop meter when present).

### Response (200)

```json
{
  "sessionId": "uuid",
  "transactionId": "txn-001",
  "chargerId": "charger-01",
  "state": "COMPLETED",
  "startTime": "2025-01-15T10:00:00Z",
  "stopTime": "2025-01-15T10:30:00Z",
  "totalEnergyWh": 50.0,
  "hasAnomalies": false,
  "anomalies": [],
  "readingsUsed": 5,
  "readingsTotal": 5
}
```

---

## GET `/chargers/{id}/status`

Charger presence and optional active session.

### Response (200)

```json
{
  "chargerId": "charger-01",
  "online": true,
  "lastSeenAt": "2025-01-15T10:00:00Z",
  "activeSessionId": "uuid-or-omitted"
}
```

`online` is true when `lastSeenAt` is within the last **5 minutes** (heartbeat-driven).

---

## Anomaly types (in session / billing payloads)

| `type` | Meaning |
|--------|---------|
| `DECREASING_METER` | Register decreased vs previous point |
| `SPIKE` | Step delta > 3× average of the five prior step deltas |
| `GAP` | > 15 minutes between consecutive meter timeline points (or start → first reading) |

---

## Notes

- **Duplicate `StopTransaction`:** Second call returns **200** with the same terminal session; energy is not recomputed.
- **MeterValues after Stop:** Allowed while session is **COMPLETED**; readings merge into billing (offline replay).
- **MeterValues after FAULTED:** Ignored (no further state or billing updates).

For domain rules and locking, see `README.md` (repository root) and `docs/REQUIREMENTS_REVIEW.md`.
