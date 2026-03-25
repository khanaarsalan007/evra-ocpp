# EVRA OCPP Session Integrity Service

Backend service that manages OCPP 1.6 charging sessions: idempotent message handling, offline replay, meter anomaly detection, and energy billing (delta accumulation, 2 decimal places).

## Run the service

```bash
go run .
```

Default listen address is `:8080`. Override with `PORT` (e.g. `PORT=3000`).

## Run tests

```bash
go test ./... -count=1
```

Scenario tests live under `tests/` (happy path, duplicate start, offline replay, out-of-order readings, decreasing meter, spike, concurrent chargers, orphan stop).

## API (summary)

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/ocpp/{charger_id}` | OCPP payload (`action`: StartTransaction, MeterValues, StopTransaction, Heartbeat) |
| `GET` | `/sessions` | List sessions (`charger_id`, `state`, `from`, `to` query filters) |
| `GET` | `/sessions/{id}` | Session detail (readings + anomalies) |
| `GET` | `/sessions/{id}/billing` | Billing summary |
| `GET` | `/chargers/{id}/status` | Online/offline (5 min heartbeat window) + active session |

## Design decisions

### Concurrency

- **No global lock on session data.** The store protects maps with `sync.RWMutex` only long enough to resolve `sessionID` / `transactionID` pointers.
- Each `Session` and each `Charger` has its own mutex; all mutations to meter readings, state, and billing run under the relevant session lock.
- **StartTransaction** uses a dedicated `startMu` on the service to serialize idempotent registration of `transactionId` and connector reservation (per `chargerId` + `connectorId`) without holding per-session locks while updating the global index.

### Anomalies and billing

- Start meter + meter readings + optional stop meter are merged into a single ordered timeline (`MeterPointsForSession`), then deduplicated.
- **Decreasing:** any step where `Wh` drops vs the previous point.
- **Spike:** current step delta exceeds 3× the average of the five step deltas immediately before it (requires at least seven points).
- **Gap:** more than 15 minutes between consecutive points, or between session start and the first meter point.
- On fault, **energy** is the sum of positive deltas over consecutive points **before** the first faulting index; anomalies are stored on the session and surfaced in APIs.

## Project layout

- **Documentation:** [`docs/`](./docs/) — [API reference](./docs/API.md), [Postman collection](./docs/postman/EVRA-OCPP-Session.postman_collection.json)
- **Code:** `internal/models`, `internal/store`, `internal/session` (handlers, state machine, anomaly, billing), `internal/api`, `internal/charger`, `tests/`
