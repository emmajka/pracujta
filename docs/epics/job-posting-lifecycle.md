# Epic: Job posting lifecycle

- Status: draft
- Scope: global
- Date: 2026-12-10

Nothing here is built. The API can create a draft with a title, company
name, description, how to apply, work time, seniority and locations. This file
is the owner's customer journey for a job posting, from draft to its end, and
the requirements that follow from it. Requirements marked "proposed" await the
owner's approval.

## Problem
An employer needs one clear path from an idea for a job to a live posting,
and to its end. The path must be fixed before payments exist, because the
customer journey cannot change later when payments, packs and invoices are
added (owner, 2026-12-10). Today the API creates a draft with a title,
company name, description, how to apply, work time, seniority and locations,
with no review, no checkout, no expiry and no history.

## Appetite
None set. The owner has no deadline.

## Solution sketch
One spine, with two places where journeys differ:

    draft -> submit -> REVIEW -> approved -> CHECKOUT -> published
                                                  -> closed | expired | removed

    REVIEW:    manual (an admin)  |  automatic (trusted employer)
    CHECKOUT:  a credit bought earlier  |  pay now  |  a mix (bulk)
               |  a free-launch grant (price 0)

- Trust level affects only the review step. Checkout always comes after
  approval, so nobody pays for a posting that is rejected.
- Pay now is buying one credit and spending it at once. There is one model
  for packs and single postings.
- Payment is confirmed by the provider's webhook, never by the browser
  returning to our site. Until then the posting stays `approved`.

States (proposed): `draft`, `pending_review`, `approved` (waits for
checkout), `published`, and the final `closed`, `expired` and `removed`. A
rejection returns the posting to `draft` with a reason. An edit of an
approved posting returns it to `draft`.

Review (proposed): the reviewer opens the submitted draft and approves it, or
rejects it with a reason. At first the owner is the reviewer (owner). What
the reviewer checks follows Google's content policies (`../research/seo.md`):
the job is real, it collects no applicant data or payment, it is not an
advertisement, the description is complete, the locations are honest, there is
a way to apply, the title has no codes, the pay range is not a
placeholder, and it is one role at one level. The endpoints are in
`../design/job-posting-api.md`.

Credits (proposed): a credit is a ledger row with an owner, a duration, a
source (bought pack, grant, later a subscription allowance), an expiry and a
status. It is a count of postings, not a money balance. An order stores the
price at purchase.

Catalog (owner, 2026-12-10): the backend stores prices for each duration
(7, 14, 30, 60 days, and more) and quantity band (1, 5, 10, 20, and more).
The employer picks both and sees the exact price. Everything is
configurable.

### Journeys (happy paths)
E is the employer, S the system, A an admin.

**J1. New employer, manual review, free launch**
1. E creates a draft and fills it in. It may be incomplete and costs
   nothing.
2. E submits. S checks the required fields. The posting is `pending_review`.
3. A approves it. The posting is `approved` and E is notified.
4. E opens checkout and picks a duration. The source is "use 1 grant
   credit", at price 0.
5. E clicks Publish. S spends the credit and sets `published` with
   `expires_at = now + duration`. The public page goes live.

**J2. Trusted employer, automatic review**
1. E submits a draft.
2. S runs the automatic checks, they pass, and the posting is `approved`.
   The log records "auto-approved" and the trust level.
3. Checkout opens at once. E clicks Publish.

**J3. Pay now: card, BLIK or pay-by-link**
1. The posting is `approved`. E picks a duration and "Pay now".
2. S creates an order for one credit and sends E to the provider.
3. E pays. The provider's webhook confirms the payment.
4. S marks the order paid, issues the credit, spends it on this posting and
   publishes. S issues an invoice for this one posting.

**J4. Pay now: bank transfer**
As J3, but E sees "awaiting payment" with the transfer details. S publishes
when the money arrives and notifies E. The approval window does not run out
while the order is open.

**J5. Buy a pack, then publish with credits**
1. E opens "Buy postings" (possible before any draft exists), picks a
   quantity and duration, for example 10 x 14 days, and sees the price.
2. E pays as in J3 or J4. The credits appear after confirmation, with an
   expiry. S issues one invoice for the pack.
3. Later, a posting is approved. Checkout shows "Use 1 credit, 9 left". E
   clicks Publish. S spends the credit and publishes at once.

At checkout E may choose "Pay now" even with credits.

**J6. Bulk: 20 approved postings, 12 credits**
1. E selects the postings and a duration.
2. The screen shows "12 credits, plus 8 to pay".
3. E confirms and pays for the 8 (J3 or J4).
4. After confirmation S spends 12 credits, redeems 8 new ones and publishes
   all 20 (all or nothing, proposed).

**J7. Renewal**
1. A published posting offers "Extend" near its expiry.
2. E picks a duration. Checkout is the same as above.
3. S sets `expires_at = current expiry + duration`. There is no review. A
   posting can be renewed up to 3 times.

**J8. Republish after expiry**
E starts a new run of an expired posting. Unchanged content goes straight
to checkout. Changed content goes through review by trust level (proposed).

**J9. Close early**
E closes the posting. It becomes `closed`, leaves the public site and
Google. There is no refund.

**J10. Agency posting for a client**
Pay now gives one invoice per posting. Credits are invoiced per pack. See
open question 4.

Later sources of payment (a subscription allowance, postpaid invoicing) plug
into the same checkout.

## Requirements
1. A draft may be incomplete and costs nothing. The required fields are
   enforced at submit.
2. Submit leads to review. Review is manual for new employers and automatic
   for trusted ones, by trust level.
3. An approved posting waits for checkout for a limited time (about 14
   days, configurable).
4. Checkout comes after approval, for every employer and every payment
   source. In the free launch the same step exists at price 0.
5. Prices come from a backend catalog by duration and quantity band. An
   order stores the price it was bought at.
6. A credit has a duration and an expiry (12 months by default,
   configurable). Credits are spent first-expiring first.
7. Spending a credit and publishing happen together. Retrying is safe.
8. Only the provider's confirmation turns a payment into credits.
9. Visibility is computed from status and `expires_at` when read. A
   background job changes the state and runs the side effects, such as
   removal from Google.
10. A renewal extends from the current expiry, up to 3 times.
11. There are no pro-rata refunds. An early close returns nothing.
12. Every state change is written to an append-only lifecycle log with the
    actor and the reason. A snapshot of the approved content is kept. See
    `../design/job-posting-storage.md`.
13. The use case checks the actor's role. The admin panel is another driving
    adapter and gets no privileges of its own.
14. A credit is returned when we remove a posting for our own error
    (proposed).
15. A promo grant of 10 free postings a month for the first 100 employers is
    a credit grant. This is the owner's plan.
16. An approval names the revision the admin reviewed, and is refused if the
    posting changed since (owner's idea).
17. While a posting is published, the fields that define which job it is
    are frozen (proposed). Which fields: open question 9.
18. The number of content edits to a live posting per run is capped
    (proposed). The value and whether it flags or refuses: open question 11.
19. Snapshots are taken at lifecycle moments only, never for draft saves
    (proposed). Details: `../design/job-posting-storage.md`.
20. A posting counts once, however many locations it has (up to 10). Lists
    and counters count postings, never locations (owner, 2026-12-11). Whether
    extra locations are priced is open (question 18). Fields:
    `../design/job-posting-fields.md`.

## Out of scope
- Choosing a payment provider, and the invoice and KSeF implementation. They
  belong to the later Payments epic, which owns the catalog, orders and
  providers.
- Employer registration and verification, which is its own epic. This epic
  only reads the trust level.
- Search, public pages, apply links and alerts.
- Subscriptions and postpaid invoicing
  (`../ideas/subscriptions-and-postpaid-billing.md`).
- Agency accounts that post for client companies
  (`../ideas/agency-accounts.md`).
- Importing postings from a careers page or feed
  (`../ideas/employer-authorized-import.md`). Bulk creation and submit: open
  question 17.

## Open questions
1. Editing a published posting: proposed in `../design/job-posting-storage.md`
   (frozen identity fields, other edits capped and snapshotted). Not
   decided.
2. Bulk publishing: all or nothing, or publish the credit-covered postings
   first?
3. Does republishing unchanged content need review?
4. Invoice per posting for agencies (backlog entry 24).
5. What happens to an approved posting when the checkout window ends?
6. Do free grants expire at the end of the month?
7. What happens when a free-launch employer uses all 10 grants? Suggested:
   a plain block with a message until payments exist.
8. Are credits shared by several users of one employer? Several users are
   later work.
9. Which fields define a posting's identity and are frozen once it is
   published? The apply link is a likely one. Depends on the field list
   (backlog entry 26).
10. May the employer edit a posting under review, or must it be withdrawn
    first? Proposed: withdraw first. The revision check applies either way.
11. The cap on live edits per run: its value, whether it flags or refuses,
    and whether a renewal resets it.
12. Over the cap: refuse (proposed) or queue the edit for review? Who may
    grant an exception?
13. May an employer schedule a start date for a posting?
14. May a published posting be paused or hidden, and does its clock stop?
15. Which checks let a trusted employer's posting be approved automatically?
    This belongs with the employer verification epic.
16. Draft deletion: hard delete when never submitted, or keep a record? The
    draft cap and the published cap values.
17. Bulk creation and submit for trusted employers. Three approaches are in
    `../ideas/bulk-posting.md`, none chosen (backlog entry 34). Proposed:
    design create, submit and checkout so that none of the three is blocked,
    for example per-item idempotency and set-based transitions.
18. Add-ons (boosts, extra locations): separate catalog items with a kind,
    or tiers? Backlog entry 36.
19. What does the trust level `verified` mean next to `new` and `trusted`,
    and how does an employer move up? `../research/verification.md` defines
    only `new` (review) and `trusted` (no review). See also question 15, and
    backlog entry 35 on drafts before the manual review.

## Stories
Written when the owner approves the shape.

## Related
`../vision.md`, `../roadmap.md`, `../design/job-posting-storage.md`,
`../design/job-posting-fields.md`,
`../research/payments.md`, backlog entries 21, 24, 26 to 31, 34 and 36, and
`../design/transactions.md`. The lifecycle needs a state change and its log
entry to commit together, which that design provides.
