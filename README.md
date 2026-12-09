# go-sepa-payments

[![CI](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml/badge.svg)](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml)

SEPA Instant payments backend in Go — the European equivalent of Pix.
Idempotent payments, SQS/SNS messaging, and a race-condition-safe ledger on AWS.

> Status: **discovery phase**. Product discovery: [docs/discovery.md](docs/discovery.md)
> (also tracked in Notion). Code starts from the foundation tasks. Nothing here
> moves real money.

## What it does

- Create an account identified by IBAN, with an initial balance.
- Send a SEPA Instant payment (EUR, between IBANs, settled in under 10 seconds).
- Never debit twice: the same idempotency key always returns the same result.
- Never overdraw: the ledger debits only with sufficient balance, even under
  concurrency.
- Process asynchronously via SQS and fan out settlement events via SNS
  (notifications, statement, antifraud).

## What it does not do (v1)

Real money, real bank integration, FX, KYC, frontend. Deliberate non-scope.

## Architecture

```text
Client → API → idempotency check → SQS → workers → DynamoDB ledger
                                  ↘ SNS fan-out → notifications / statement
```

- **API**: `POST /payments`, `GET /payments/{id}`, `GET /accounts/{iban}/statement`
- **Idempotency**: DynamoDB conditional write on the idempotency key; a retry
  returns the stored result instead of re-executing.
- **Ledger**: conditional debit on balance + version, so concurrent debits
  cannot overdraw the account.

## Stack

Go, AWS (SQS, SNS, DynamoDB, Lambda/API Gateway or ECS), LocalStack for
local development.

## Run locally

```bash
docker compose up -d   # LocalStack: SQS, SNS, DynamoDB on :4566
go run ./cmd/api        # API on :8080, /health
```

## Project layout

```text
cmd/api/                  # HTTP API entrypoint
docs/discovery.md         # product discovery: problem, personas, scope
.github/workflows/ci.yml  # build, vet, test on every push/PR
docker-compose.yml        # LocalStack for local development
```

## Roadmap

1. Discovery — product rules, architecture, data model
2. Foundation — repo, IBAN validation, LocalStack, CI
3. Accounts & payments API
4. Idempotency
5. Messaging (SQS worker, SNS fan-out, retry + DLQ)
6. Race-condition-safe ledger
7. Observability, deploy, README
8. Interview story rehearsal and portfolio review
