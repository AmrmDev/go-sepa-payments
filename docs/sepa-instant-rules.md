# SEPA Instant rules (issue #2)

> Mapped 2026-12-09. Sources: EPC SCT Inst rulebook, Regulation (EU) 2024/886
> (Instant Payments Regulation, IPR), ECB/TIPS and EBA Clearing documentation.
> Where a rule is a product decision rather than a scheme rule, it says so.

## 1. What SCT Inst is

- **SEPA Instant Credit Transfer (SCT Inst)**: a euro credit transfer between
  accounts in the SEPA area, credited to the payee in **under 10 seconds**,
  **24 hours a day, 365 days a year**.
- Scheme live since **21 November 2017**, managed by the European Payments
  Council (EPC).
- SEPA covers **36 countries**: the EU, the UK, Switzerland, Norway, Iceland,
  Liechtenstein and others.
- Contrast with standard SCT (non-instant): up to one business day, no
  regulatory per-transaction cap.

## 2. Time limits

| Rule | Value |
| --- | --- |
| Maximum execution time | **10 seconds** from receipt of the instruction |
| Availability | 24/7/365, including weekends and holidays |
| If 10 seconds pass without confirmation | the payment is rejected/returned; the payer must be told, and no debit may stand without settlement |

Product consequence: our worker must treat a settlement that exceeds the
timeout as failed, and the API must never report success without a confirmed
settlement (see the failure modes in `docs/discovery.md`).

## 3. Amount limits

- **Scheme history**: the SCT Inst rulebook capped each transaction at
  **€100,000** from 1 July 2020.
- **Current position**: the **2025 SCT Inst rulebook (in effect 5 October
  2025) removed the €100,000 cap**, and the IPR sets no maximum amount.
  Individual banks may still apply their own limits, and customers can set
  their own per-transaction or daily limit.
- **Product decision (v1)**: our API enforces a configurable maximum of
  **€100,000 per payment** and rejects anything above it with a clear error.
  It is a product limit, not a scheme limit, and it is documented as such.
- Currency: **EUR only**. Any other currency is rejected at validation.

## 4. IBAN format

- **IBAN** (ISO 13616): up to **34 characters** — 2-letter country code + 2
  check digits + the national account number (BBAN).
- Examples (all with valid mod-97 check digits, so they pass validation):
  `DE89 3704 0044 0532 0130 00` (Germany, 22 chars),
  `FR14 2004 1010 0505 0001 3M02 606` (France, 27 chars),
  `PT77 0000 0000 0000 0000 0000 0` (Portugal, 25 chars — note the check
  digits are 77 for this all-zero BBAN; a `PT50 …` version is format-only
  and fails mod-97, remainder 71).
- **Validation is mod-97**: move the first 4 characters to the end, convert
  letters to numbers (A=10 … Z=35), and the remainder of the division by 97
  must be 1. Implemented in issue #6.
- An IBAN identifies the account; it does not prove who owns it — that is
  what Verification of Payee is for.

## 5. Verification of Payee (VoP)

- Required by the IPR (Regulation (EU) 2024/886, Article 5c): before the
  payer authorises a euro credit transfer, the payer’s provider must check
  that the **payee name matches the IBAN**.
- Mandatory for euro-area providers since **9 October 2025**; for providers
  in non-euro Member States from **9 July 2027**. The check is **free of
  charge** for the user.
- Possible outcomes: **match**, **close match**, **no match**, or
  **verification not possible**. The payer is shown the result and decides
  whether to proceed.
- **Product decision (v1)**: no live VoP integration (no real bank). The API
  accepts a `payee_name` field and stores it; a VoP-style check is a
  documented future step, not v1 scope.

## 6. Instant Payments Regulation — dates that matter

| Date | What applies (euro area) |
| --- | --- |
| 8 April 2024 | IPR enters into force |
| 9 January 2025 | PSPs must **receive** instant transfers; instant must cost no more than a regular transfer |
| 9 October 2025 | PSPs must **send** instant transfers; Verification of Payee mandatory |
| 9 April 2027 | Payment/e-money institutions must send and receive |

Non-euro Member States follow later: receive from 9 January 2027, send and
VoP from 9 July 2027. Price parity (no extra charge for instant) and daily
sanctions screening apply throughout.

## 7. How the money moves (rails)

- **TIPS** (TARGET Instant Payment Settlement, ECB): the central-bank
  settlement service for instant payments in euro.
- **RT1** (EBA Clearing): the private-sector instant payment system.
- Both settle in central-bank money, in real time. Our project simulates
  this with SQS + a ledger; it does not connect to either rail.
- Messages follow **ISO 20022**: `pain.001` (customer instruction) and
  `pacs.008` (bank-to-bank transfer) are the reference formats.

## 8. Rules our API enforces (checklist for issues #9–#14)

- [ ] Amount in EUR, > 0, ≤ €100,000 (product limit).
- [ ] Origin and destination IBANs valid (mod-97) and different.
- [ ] Idempotency key required; a retry returns the stored result.
- [ ] Balance sufficient at debit time; never negative, even concurrently.
- [ ] Every payment carries a status: received → processing → settled/failed.
- [ ] A payment that is not confirmed within 10 seconds is failed, not left hanging.
