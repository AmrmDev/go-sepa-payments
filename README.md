# go-sepa-payments

[![CI](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml/badge.svg)](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml)

SEPA Instant payments backend in Go — the European equivalent of Pix.
Idempotent payments, SQS/SNS messaging, and a race-condition-safe ledger on AWS.

> Status: **accounts & payments API**. Discovery is done
> ([docs/discovery.md](docs/discovery.md), rules, architecture, data model),
> IBAN validation, the accounts API and `POST /payments` are implemented.
> Nothing here moves real money.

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

## Accounts

- `POST /accounts` — create an account: `{"iban": "…", "initial_balance_cents": 0}`.
  IBAN is validated (mod-97, issue #6); duplicate IBAN → 409, invalid → 400.
- `GET /accounts/{iban}` — fetch an account by IBAN; missing → 404.

Balances are in euro cents, never float. The store is in-memory for now
(local dev and tests); DynamoDB arrives with the worker/ledger work.

### Test accounts (seeded on every startup, in-memory only)

| IBAN | Balance | Use |
| --- | --- | --- |
| `DE89 3704 0044 0532 0130 00` | €10,000,000.00 (1,000,000,000 cents) | Payer for tests — covers 100 maximum-size (€100,000) payments |
| `FR14 2004 1010 0505 0001 3M02 606` | €0.00 | Payee for test payments |

```bash
curl localhost:8080/accounts/DE89370400440532013000
curl -X POST localhost:8080/accounts \
  -H 'Content-Type: application/json' \
  -d '{"iban": "GB29 NWBK 6016 1331 9268 19", "initial_balance_cents": 50000}'
```

## Payments

- `POST /payments` — create a payment, returns **202 Accepted** with the
  payment in status `received`. The balance is **not** moved here —
  settlement is the worker's job (issues #15–#18).
  ```json
  {"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 5000, "currency": "EUR"}
  ```
  Validation (issue #10): both IBANs (mod-97), payer ≠ payee, payee name
  required, amount > 0 and ≤ €100,000 (10,000,000 cents), currency EUR.
  Invalid input → 400; payer or payee account missing → 404.

```bash
curl -X POST localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 5000, "currency": "EUR"}'
```

## Project layout

```text
cmd/api/                           # HTTP API entrypoint (+ test account seeds)
internal/domain/                   # pure rules: IBAN validation, Account, Payment
internal/application/              # use cases: AccountService, PaymentService
internal/infrastructure/memory/    # in-memory repositories (dev/tests)
internal/transport/http/           # HTTP handlers: accounts, POST /payments
docs/discovery.md                  # product discovery: problem, personas, scope
docs/architecture.md               # architecture, trade-offs, resource naming
docs/data-model.md                 # DynamoDB tables (issue #4)
.github/workflows/ci.yml           # build, vet, test on every push/PR
docker-compose.yml                 # LocalStack for local development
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
