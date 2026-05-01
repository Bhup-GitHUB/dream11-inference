# Dream11 Inference MVP

Backend-only Go MVP for a Dream11-style experimentation and causal inference platform.

## Run

```bash
go run ./cmd/server
```

## Demo

```bash
curl -s -X POST localhost:8080/v1/demo/seed
curl -s -X POST localhost:8080/v1/causal/jobs \
  -H 'Content-Type: application/json' \
  -d '{"name":"Impact of deposit failure on wallet spend"}'
curl -s localhost:8080/v1/causal/jobs/job-1
```

## What It Shows

- Feature flag service for static config, A/B experiments, and bandit routing
- Payment and game services using runtime decisions
- Kafka-like event bus implemented in memory for MVP speed
- Warehouse and feature store built from emitted events
- Causal job API using treatment/control cohorts and propensity matching

## Main Routes

```text
GET  /health
POST /v1/flags/evaluate
GET  /v1/flags/{key}
POST /api/payment/deposit
POST /api/game/join-contest
POST /v1/causal/jobs
GET  /v1/causal/jobs/{id}
POST /v1/demo/seed
GET  /v1/events
GET  /v1/features
```
