# go-sepa-payments

[![CI](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml/badge.svg)](https://github.com/AmrmDev/go-sepa-payments/actions/workflows/ci.yml)

SEPA Instant payments backend in Go — the European equivalent of Pix.
Idempotent payments, SQS/SNS messaging, and a race-condition-safe ledger on AWS.

> Status: **accounts & payments API**. Discovery, SEPA rules, architecture and
> data model are documented; IBAN validation, the accounts API,
> `POST /payments`, `GET /payments/{id}` and the account statement are
> implemented and tested. Idempotency, the SQS worker,
> the ledger and DynamoDB are designed but not implemented yet — see
> [Current status](#current-status). Nothing here moves real money.

## Current status

Implemented today (in-memory stores, no AWS yet):

| Capability | Endpoint / issue | Notes |
| --- | --- | --- |
| Health check | `GET /health` | |
| IBAN validation | issue #6 | ISO 13616 mod-97, country lengths |
| Create account | `POST /accounts` (#9) | IBAN + initial balance in cents |
| Read account | `GET /accounts/{iban}` (#9) | |
| Create payment | `POST /payments` (#10) | Validation only; status `received`, **balance is not moved** |
| Read payment | `GET /payments/{id}` (#11) | Follow the status lifecycle after the 202 |
| Account statement | `GET /accounts/{iban}/statement` (#11) | Ledger entries, newest first; empty until settlement writes entries (#16/#19) |
| CI | `.github/workflows/ci.yml` | fmt, build, tests + 95% coverage gate, security (govulncheck + gosec) |

Designed, not implemented yet:

| Capability | Issue | Design |
| --- | --- | --- |
| Idempotency key (no double debit on retry) | #12–#14 | [docs/data-model.md](docs/data-model.md) §4 |
| SQS publish + settlement worker + SNS fan-out | #15–#18 | [docs/architecture.md](docs/architecture.md) §2 |
| Race-condition-safe ledger (conditional debit) | #19–#20 | [docs/data-model.md](docs/data-model.md) §2 |
| DynamoDB persistence, observability, deploy | #21–#23 | [docs/architecture.md](docs/architecture.md) §8–§9 |

## What it does (target design)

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

Full design, trade-offs, failure modes and the FinOps decision (Lambda now,
revisit above ~5M payments/month) are in
[docs/architecture.md](docs/architecture.md). Product discovery is in
[docs/discovery.md](docs/discovery.md), the SEPA Instant rules in
[docs/sepa-instant-rules.md](docs/sepa-instant-rules.md), and the DynamoDB
data model in [docs/data-model.md](docs/data-model.md).

## Stack

- **Go 1.26** (CI pins 1.26.12 — see [CI](#ci) for why the exact patch matters)
- AWS target: Lambda + API Gateway, SQS, SNS, DynamoDB
  ([docs/architecture.md](docs/architecture.md) §8–§9)
- LocalStack for local AWS emulation (needed once messaging lands, #15)
- No third-party Go dependencies yet — standard library only

## Run locally

The API runs standalone today (in-memory stores, seeded test accounts):

```bash
go run ./cmd/api        # API on :8080, /health
```

LocalStack is only needed for the messaging work (issues #15–#18):

```bash
docker compose up -d   # LocalStack: SQS, SNS, DynamoDB on :4566
```

## API reference

| Method & path | Success | Errors | Notes |
| --- | --- | --- | --- |
| `GET /health` | 200 | — | `{"status":"ok","service":"go-sepa-payments"}` |
| `POST /accounts` | 201 | 400 invalid, 409 duplicate | Body: `{"iban":"…","initial_balance_cents":0}` |
| `GET /accounts/{iban}` | 200 | 400 invalid IBAN, 404 missing | IBAN with or without spaces |
| `POST /payments` | 202 | 400 invalid, 404 unknown account | See [Payments](#payments); status `received` |
| `GET /payments/{id}` | 200 | 404 unknown id | Current payment status |
| `GET /accounts/{iban}/statement` | 200 | 400 invalid IBAN, 404 missing | Ledger entries newest first; `entries: []` until settlement |

All money is in euro cents (integer), never float.

## Accounts

- `POST /accounts` — create an account: `{"iban": "…", "initial_balance_cents": 0}`.
  IBAN is validated (mod-97, issue #6); duplicate IBAN → 409, invalid → 400.
- `GET /accounts/{iban}` — fetch an account by IBAN; missing → 404.

The store is in-memory for now (local dev and tests); DynamoDB arrives with
the worker/ledger work.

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

- `GET /payments/{id}` — read a payment back and follow its status
  (`received` today; the worker moves it to `settled`/`failed` in
  issues #15–#18). Unknown id → 404.
- `GET /accounts/{iban}/statement` — the account's ledger entries,
  newest first. Entries are written by settlement, so the statement is
  empty (`"entries": []`) until issues #16/#19 land. A `received`
  payment has not moved money and never shows up here.

```bash
curl -X POST localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{"from_iban": "DE89 3704 0044 0532 0130 00", "to_iban": "FR14 2004 1010 0505 0001 3M02 606", "payee_name": "Marie Dupont", "amount_cents": 5000, "currency": "EUR"}'
```

## CI

Four parallel jobs on every push and pull request to `main`
([.github/workflows/ci.yml](.github/workflows/ci.yml)):

| Job | What it checks |
| --- | --- |
| `go fmt` | `gofmt -l .` must be empty |
| `build` | `go vet ./...` and `go build ./...` |
| `tests` | `go test -race` with coverage; **fails below 95% total coverage** |
| `security` | `govulncheck ./...` (known CVEs, including the Go stdlib) and `gosec ./...` (static security scan) |

The Go version is pinned to **1.26.12** in every job. That exact patch
matters: `govulncheck` also reports vulnerabilities in the Go standard
library itself, and Go 1.26.11 (what `setup-go` installs for `"1.26"`)
still carries GO-2026-7052, fixed in 1.26.12. If the security job fails on
the toolchain, update the pin — do not ignore the alert.

## Project layout

```text
cmd/api/                           # HTTP API entrypoint (+ test account seeds)
internal/domain/                   # pure rules: IBAN validation, Account, Payment
internal/application/              # use cases: AccountService, PaymentService
internal/infrastructure/memory/    # in-memory repositories (dev/tests)
internal/transport/http/           # HTTP handlers: accounts, payments, statement
docs/discovery.md                  # product discovery: problem, personas, scope
docs/sepa-instant-rules.md         # SCT Inst rules the code follows
docs/architecture.md               # architecture, trade-offs, FinOps, naming
docs/architecture.drawio           # happy-path diagram (draw.io)
docs/data-model.md                 # DynamoDB tables (issue #4)
.github/workflows/ci.yml           # fmt, build, tests + coverage, security
docker-compose.yml                 # LocalStack for local development
```

## Roadmap

1. ✅ Discovery — product rules, architecture, data model (#1–#4)
2. 🔄 Foundation — repo, IBAN validation, LocalStack, CI (#5–#8; IBAN #6 and CI done, structured logs in #8 still open)
3. ✅ Accounts & payments API (#9–#11)
4. ⏳ Idempotency (#12–#14)
5. ⏳ Messaging — SQS worker, SNS fan-out, retry + DLQ (#15–#18)
6. ⏳ Race-condition-safe ledger (#19–#20)
7. ⏳ Observability, deploy, README (#21–#23)
8. ⏳ Interview story rehearsal and portfolio review (#24–#25)
