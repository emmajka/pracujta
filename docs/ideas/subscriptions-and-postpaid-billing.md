# Subscriptions and postpaid billing

- Status: idea
- Date: 2026-12-10
- Scope: global

Besides single postings and packs, an employer could buy a subscription that
gives an allowance of postings per month, and a large employer could be
billed afterwards by monthly invoice. Both would be new payment sources in
the same checkout, so the journeys in `epics/job-posting-lifecycle.md` do
not change.

Why it might matter: employers with steady hiring may prefer a predictable
cost and one invoice. Rocket Jobs sells "unlimited access" through a contact
form, with no price shown and no stated length (`research/payments.md`).
Jooble's terms describe a postpaid balance next to a prepaid one. Both are
thin evidence.

Open questions:
- Is an allowance a credit grant that repeats each month? It would fit the
  credit ledger.
- Postpaid means we carry the credit risk. Only verified employers, with a
  limit, and what happens on a late payment?
- Invoicing and VAT for a recurring charge, and KSeF (backlog entry 21).
- Cancellation, and what happens to unused allowance.
- Whether it is worth building before the first paying employers show what
  they ask for.
- The unit of an allowance (owner, 2026-12-20, with our arithmetic in
  `research/revenue.md`): a count of postings lets every posting take the
  longest duration. Posting-days, a cap on each posting's duration, or
  concurrent active slots (as JOIN sells) avoid that. Proposed: posting-days.
- A subscriber discount on the price of postings, and extra features such as
  chat or an ATS in a premium plan: the price lookup takes a plan modifier.
  No source says what employers pay extra for. The trust level and per-plan
  limits are in `employer-properties.md`.
