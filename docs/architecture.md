# Architecture (issue #3)

> Designed 2026-12-09. Implements the rules in `docs/sepa-instant-rules.md`
> and the scope in `docs/discovery.md`. The data model is detailed in issue #4.
>
> Diagram (happy path, AWS icons): [architecture.drawio](architecture.drawio)
> — open it in draw.io (app.diagrams.net).
>
> **Implementation status (2026-12-21):** this document describes the target
> design. Implemented so far: API validation and intake — IBAN mod-97 (#6),
> accounts (#9), `POST /payments` creating a `received` payment (#10),
> `GET /payments/{id}` and the statement read side (#11), all with
> in-memory stores. Not implemented yet: idempotency check (#12–#14),
> SQS publish and settlement worker (#15–#18), ledger (#19–#20) and DynamoDB
> persistence. The repository ports (`AccountRepository`, `PaymentRepository`)
> are where the in-memory stores will be swapped for DynamoDB.

## 1. The big picture

```text
                         ┌─────────────────────────────┐
                         │        SNS topic            │
                         │      payment.settled        │
                         │   ┌──────────┐ ┌────────┐  │
                         │   │ notifi-  │ │ state- │  │
                         │   │ cation   │ │ ment   │  │
                         │   └──────────┘ └────────┘  │
                         └──────────────▲──────────────┘
                                        │ publish
                                        │
Client ──▶ API ──▶ idempotency ──▶ SQS queue ──▶ Worker ──▶ Ledger
 (Go)        check (DynamoDB)    (payments)     (settle)   (DynamoDB)
               │                     │  DLQ ▲              ▲
               │                     └──▶ retry           │ conditional
               ▼                                            │ debit
         Payment record                               Accounts + entries
         status: received
```

One sentence: **the API accepts and records, the queue decouples, the worker
settles, the ledger is the source of truth, and SNS tells everyone else.**

## 2. Request flow (happy path)

1. `POST /payments` with `Idempotency-Key` header (from issue #12), from IBAN,
   to IBAN, amount in euro cents (`amount_cents`, integer — never float),
   payee name and currency `EUR`.
2. **Validate** (sync, < 200 ms): IBANs pass mod-97, amount > 0 and ≤ €100,000
   (product limit), origin ≠ destination, currency is EUR.
3. **Idempotency check** (DynamoDB conditional write): first time, store the
   key with the request hash and status `received`; a retry with the same key
   returns the stored result without re-executing.
4. **Create the payment record** (status `received`) and **publish to SQS**.
   The API answers **202 Accepted** with the payment id — it does not wait
   for settlement.
5. **Worker** consumes the message: re-validates, checks the balance, and
   performs a **conditional debit** (balance + version) on the ledger. On
   success it writes the ledger entry, marks the payment `settled`, and
   **publishes `payment.settled` to SNS**.
6. **SNS fan-out**: the notification subscriber and the statement subscriber
   react independently. Adding a third subscriber (e.g. antifraud) changes
   nothing in the worker.
7. Client polls `GET /payments/{id}` or reads
   `GET /accounts/{iban}/statement`.

## 3. Components

| Component | Technology | Responsibility |
| --- | --- | --- |
| API | Go, Clean Architecture (handler → service → repository) | Validate, dedupe, record, enqueue, answer |
| Idempotency store | DynamoDB | Key → stored result, conditional write |
| Queue | SQS standard queue + DLQ | Decouple intake from settlement; buffer peaks |
| Worker | Go (same codebase, second entrypoint) | Consume, settle, publish events |
| Ledger | DynamoDB | Accounts (balance + version) and ledger entries |
| Events | SNS topic `payment.settled` | Fan-out to notification and statement |
| Observability | Structured logs, CloudWatch metrics + alarms | Latency, queue depth, DLQ count, failed settlements |

Local development runs all of this on **LocalStack** (SQS, SNS, DynamoDB on
:4566). Production target is AWS with **Lambda + API Gateway** (decision in
§8; revisit above ~5M payments/month sustained, in issue #22).

## 4. Decisions and trade-offs

### Async settlement via SQS instead of a synchronous debit
- **Why**: intake stays fast and independent from settlement; peaks are
  absorbed by the queue; a failed settlement can be retried without the
  client retrying.
- **Cost**: the client does not get the final result in the first response —
  it must poll `GET /payments/{id}`. The system is eventually consistent
  between “received” and “settled”.
- **Interview line**: “I trade immediate confirmation for resilience: the
  API never blocks on the ledger, and a slow worker never fails a payment
  intake.”

### DynamoDB instead of Postgres
- **Why**: single-digit millisecond reads/writes, conditional writes are
  native (the whole idempotency and ledger design depends on them), and it
  fits the serverless story.
- **Cost**: no joins and no ad-hoc queries — the statement endpoint reads a
  pre-built view (the ledger entries per account). If reporting gets complex,
  that is the first thing to revisit.
- **Interview line**: “I chose the store around the operation I need most:
  a conditional write. Everything else is a consequence.”

### SNS fan-out instead of calling notification/statement directly
- **Why**: the worker does one job (settle) and does not know who cares
  about the result. New consumers subscribe without touching the worker.
- **Cost**: one more moving part, and subscribers must be idempotent too —
  SNS can deliver twice.

### At-least-once delivery everywhere
- SQS and SNS deliver **at least once**. So the worker’s settlement must be
  idempotent: the payment id is the dedup key, and the conditional debit
  makes a second processing a no-op instead of a second debit.

### 202 Accepted, not 200 OK
- The API confirms **receipt**, not settlement. Returning 200 would be a lie:
  the money has not moved yet.

## 5. Failure modes

| Failure | Behaviour |
| --- | --- |
| Duplicate `POST` (same key) | Stored result returned, no second debit |
| Two debits at once | Conditional write on balance + version; one wins, the other is rejected and the payment fails cleanly |
| Worker crashes mid-debit | SQS redelivers; the conditional debit makes the retry safe |
| Worker fails repeatedly | After N attempts the message goes to the **DLQ**; an alarm fires; no silent loss |
| Settlement exceeds 10 s | Payment is marked `failed`, the client is told, no debit stands without settlement |
| SNS subscriber down | Settlement already happened; the event is retried by SNS, the subscriber catches up |

## 6. The 10-second budget

API validation + idempotency + enqueue: **< 500 ms**. Queue wait + worker
settle + SNS publish: **< 9 s** in the normal case. The budget is enforced by
the worker: if settlement cannot finish in time, the payment fails instead of
finishing late and looking instant.

## 7. What is deliberately not here (yet)

- Real bank rails (TIPS/RT1) and live Verification of Payee — simulated.
- Authentication/authorization — out of v1 scope, noted as a gap.
- ECS vs Lambda for production — Lambda for now, see §8; final call in issue #22.

## 8. FinOps — Lambda vs containers

### What Lambda costs

- Pricing (x86, 2026): **$0.20 per 1M requests + $0.0000166667 per GB-second**.
  Free tier: 1M requests + 400,000 GB-s per month, permanent.
- At 512 MB and 200 ms per invocation, one invocation costs **~$1.87 per 1M**.
  Each payment is 2 invocations (API + worker). Adding API Gateway ($1.00/1M),
  SQS, SNS and DynamoDB, the all-in cost is roughly **$10 per 1M payments**.

### Cost by volume (approximate, all-in)

| Payments / month | Total / month |
| --- | --- |
| 1M | ~$0 (free tier) |
| 10M | ~$100 |
| 100M | ~$1,000 |
| 1B | ~$10,000 |
| 6B (Pix scale) | ~$60,000 |

### Why the SEPA comparison is not Pix

- SCT Inst processed **10.1B payments in 2025**, but spread across **~2,817
  PSPs**. Scheme volume is not one participant's volume.
- Pix did **63.8B transactions in 2024** as a single system, with a record day
  of 252M transactions.
- A mid-size PSP at 10–50M payments/month pays roughly $100–500/month on
  Lambda. At that scale Lambda is financially viable.

### Break-even

- Above **~5M payments/month sustained**, a small Fargate task (~$18/month,
  0.5 vCPU + 1 GB, always on) beats Lambda on pure compute. Above 100M/month
  the gap is large.
- Lambda wins on spiky or unpredictable traffic and zero operations: it scales
  to zero and there is nothing to run. Containers win on high, steady volume,
  where cost is fixed instead of per request.

### What to watch at scale

- Default concurrency limit of **1,000 simultaneous executions** (raiseable).
- Cold starts: Go is fast, but they exist; provisioned concurrency costs extra.
- **CloudWatch Logs** are billed per GB ingested — at billions of requests,
  log volume is a real cost line. Log lean.
- At Pix scale the bigger bill is usually DynamoDB and data transfer, not
  Lambda itself.

### Decision

**Lambda now.** At portfolio scale (no real traffic) it is free and
zero-operations. Revisit when sustained volume passes ~5M payments/month, in
issue #22. The swap is contained: the API and the worker are separate
entrypoints, so moving them to ECS changes the runtime, not the design.

## 9. Resource naming (approved 2026-12-09)

Convention: prefix `sepa-`, kebab-case, and the name says what the resource
does, not the technology. No environment suffix in v1; production adds `-prod`
at deploy time, not in the base name. All names respect AWS limits (Lambda ≤
64 chars; SQS queue ≤ 80; SNS topic ≤ 256; hyphens allowed everywhere).

| Resource | Name |
| --- | --- |
| API Gateway | `sepa-payments-gateway` |
| Lambda — API (Go) | `sepa-payments-api` |
| Lambda — settlement worker | `sepa-payments-worker` |
| Lambda — notification subscriber | `sepa-payments-notification` |
| Lambda — statement subscriber | `sepa-payments-statement` |
| SQS queue | `sepa-payments-queue` |
| SQS dead-letter queue | `sepa-payments-dlq` |
| SNS topic | `sepa-payment-settled` (event: `payment.settled`) |

DynamoDB table names are defined with the data model in issue #4.
