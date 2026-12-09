# Architecture (issue #3)

> Designed 2026-12-09. Implements the rules in `docs/sepa-instant-rules.md`
> and the scope in `docs/discovery.md`. The data model is detailed in issue #4.
>
> Diagram (happy path, AWS icons): [architecture.drawio](architecture.drawio)
> — open it in draw.io (app.diagrams.net).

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

1. `POST /payments` with `Idempotency-Key` header, from IBAN, to IBAN,
   amount in EUR, payee name.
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
:4566). Production target is AWS (ECS or Lambda + API Gateway — decided in
issue #22).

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
- ECS vs Lambda for production — decided in issue #22, not here.
