# Discovery — SEPA Instant payments backend

> Status: **approved discovery**. Written 2026-12-09, after researching SEPA, SCT Inst,
> IBAN, TIPS/RT1, ISO 20022, PSD2 and Verification of Payee.
> Day-to-day tracking lives in Notion (Projeto SEPA em Go, Backlog SEPA) and in
> GitHub issues #1–#25. Nothing here moves real money.
>
> Implementation status lives in the README ("Current status" table): as of
> 2026-12-13, IBAN validation, accounts and `POST /payments` are implemented;
> idempotency, messaging and the ledger are still design only.

## 1. The problem

Brazilian backend developers who want to work in Europe need to prove they
understand European payments, not only Pix. European recruiters do not know
Pix — but they know SEPA. This project closes that gap: a SEPA Instant
payments backend the author can show, explain and defend in an interview,
built while fixing his own weak topics (idempotency, messaging, race
conditions) by building instead of memorizing.

SEPA Instant (SCT Inst) is the European equivalent of Pix: a credit transfer
between IBANs, in euros, settled in under 10 seconds, 24/7.

## 2. Who it is for (personas)

1. **The European recruiter** — wants to see real code, architecture
   decisions and trade-offs, not a copied tutorial. Reads the README first,
   then the code.
2. **The interviewing engineer** — will ask “why SQS instead of a direct
   call?”, “what if the payment is sent twice?”, “what if two debits arrive
   at the same time?”. Every design decision in this project is an answer
   to one of those questions.
3. **Pedro, the author** — uses the project to fix idempotency, SQS/SNS and
   concurrency by building, and to turn Pix experience into a story a
   European interviewer understands.

## 3. What the product does

- Create an account identified by an IBAN, with an initial balance.
- Send a SEPA Instant payment (EUR, between IBANs, settled in under 10
  seconds).
- Guarantee idempotency: the same idempotency key always returns the same
  result; a retry never debits twice.
- Process asynchronously via SQS and fan out settlement events via SNS
  (notifications, statement, antifraud).
- Let the user query a payment status and an account statement.
- Keep a full audit trail: every payment has a status
  (received → processing → settled/failed) and a history.

## 4. What it does not do (v1)

Real money, real bank integration, FX, KYC, frontend. This is deliberate
non-scope — and being able to say so in an interview is part of the point.

## 5. Business rules

- SEPA Instant: up to 10 seconds, 24/7, in EUR, between IBANs.
- Idempotency: same key, same result; a resend returns the stored result
  without re-executing.
- Balance never goes negative: a debit only happens with sufficient balance,
  even under concurrency.
- Every payment has a status and a history (auditability).

## 6. Risks and open questions

- **PSD2 / GDPR**: what would change if this were real production? (Answered
  in the README, not in code.)
- **Consistency**: eventual vs strong — where do we accept eventual
  consistency, and where not?
- **Failure modes**: what happens when the worker crashes mid-debit? When a
  payment is duplicated? When settlement takes longer than 10 seconds?
- **Limits**: confirmed in issue #2 — the 2025 SCT Inst rulebook removed the
  old €100,000 cap and the IPR sets no maximum; v1 keeps €100,000 as a
  documented product limit. Verification of Payee is mandatory in the euro
  area since 9 Oct 2025; v1 stores the payee name with no live VoP
  integration. Details in `docs/sepa-instant-rules.md`.

## 7. What “discovery done” means

Issues #1–#4 closed: this document approved, SEPA Instant rules mapped,
architecture drawn with trade-offs, and the data model defined (account,
payment, ledger, idempotency key). Only then does feature code start —
beginning with IBAN validation (issue #6).
