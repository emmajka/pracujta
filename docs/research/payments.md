# Payments research

- Scope: global
- Last checked: 2026-12-10

How competitors take payment, which payment methods can be reversed by the
payer, and what that means for the checkout design. Confidence labels are
explained in `README.md`. Nothing here is legal or tax advice.

## How competitors sell
Read on 2026-12-10, signed out, public pages only.

justjoin.it and rocketjobs.pl (one employer panel on rocketjobs.com).
Verified, from the owner's own pages:
- Payments are handled by Paynow. The pages do not list the methods (card,
  BLIK, transfer). https://rocketjobs.com/rekrutacja
- An employer buys a single ad, or a pack of up to 5, online in the employer
  panel, without an account manager. Ads from a pack are valid for 9 months.
  Pack prices are not shown. https://rocketjobs.com/rekrutacja and
  https://rocketjobs.com/wspolpraca
- Volume discounts: 2 ads minus 15%, 3 minus 20%, 5 minus 25%. The page does
  not say which prices they apply to (see `market.md`).
- "Unlimited access" (a subscription-like offer) is on the cooperation page
  only. It has no price, only a contact form. Its length and whether it
  recurs are not stated.
- The panel lists purchased products and invoices. Not stated: when invoices
  are issued, the invoice details, KSeF, refund terms, and whether an ad
  goes live before payment clears.

Jooble. Secondary, from summaries of its landing page and terms:
- Landing page: pay by card or bank transfer, invoice sent automatically.
- Terms (effective 18 June 2026): fees by clicks received, a prepaid or a
  postpaid balance, monthly billing. Refunds are at Jooble's discretion with
  a 50 USD fee, and none below 50 USD. The terms and the landing page's fixed
  packages are not reconciled.
  https://pl.jooble.org/post-a-job and https://pl.jooble.org/info/terms

Not found: payment methods, packs and refund rules for pracuj.pl, No Fluff
Jobs (blocked) and OLX Praca.

Vendor view (vendor, not independent): job board software vendors describe a
duration-based single ad, with subscriptions and bulk credit packs added on
top. https://cavuno.com/blog/job-board-pricing-models

## Can the payer take the money back
Source: Stripe's documentation, read through a summary by a smaller model, so
treat it as secondary. We have not read any Polish provider's terms.

| Method | Reversible by the payer | Notes |
|--------|-------------------------|-------|
| Card | Yes | Dispute with the issuer, typically within 120 days, resolved in 2 to 3 months. The seller answers within 7 to 21 days. A dispute fee applies. |
| BLIK | Yes | Dispute. Stripe says Polish law generally allows up to 13 months. The seller has 12 days to respond. Confirmation is immediate. |
| Pay by link (Przelewy24) | Stripe says no chargeback process | Confirmation is immediate. Settlement takes up to 2 business days. |
| SEPA direct debit | Yes | 8 weeks without a reason, up to 13 months if unauthorized. |
| Bank transfer (EUR) | Not by the payer | The payer's bank can send a recall, and the seller may accept or reject it. Confirmation is delayed. |

Pages: https://docs.stripe.com/disputes/how-disputes-work,
https://docs.stripe.com/payments/blik, https://docs.stripe.com/payments/p24,
https://docs.stripe.com/payments/bank-transfers and
https://docs.stripe.com/payments/sepa-debit

Polish bank rules (secondary, a Financial Ombudsman presentation): a bank
refunds an unauthorized transaction by the next business day, and the bank
carries the burden of proof.
https://rf.gov.pl/wp-content/uploads/2024/04/Prezentacja-Nieautoryzowane-transakcja-27_10_2020-1.pdf

There is no moment when a card or BLIK payment becomes final, and the windows
last months, so waiting before publishing does not remove the risk.

## What this means for our design
Analysis, to be decided in design, not a decision.
- Know the payer: only manually verified employers pay. Stolen-card fraud
  becomes rare, and most disputes are friendly fraud, which evidence can
  fight (see `design/job-posting-storage.md` for the history we would keep).
- Match methods to trust: a new employer's first purchase by pay-by-link or
  bank transfer, then cards and BLIK after a clean history.
- Detect: the provider's dispute webhook suspends the posting, blocks new
  publishing by that employer and flags the account.
- Cap the exposure: limit what a new employer can owe unsettled. At about
  130 to 160 PLN a posting a lost dispute is cheap.
- Keep a reversible ledger: each credit records its source order, so a lost
  dispute cancels the unused credits and the postings published with them.
- Reconcile transfers: a posting goes live when the money shows, and the
  payer's name is compared with the verified company.

## Not verified
- Terms of Polish providers (Przelewy24, PayU, Paynow): disputes, settlement
  and fees. Not read.
- Whether 3-D Secure moves dispute liability to the issuer, and who bears the
  loss afterwards.
- Whether Polish consumer-style protections apply to business payers, and
  whether a provider can recover funds from us.
- VAT treatment of prepaid credits (possibly vouchers), invoices for advance
  payments, and KSeF corrections. See backlog entry 21.
- Refund and edit terms of the competitors above.
