# Vision

- Status: draft
- Scope: global
- Date: 2026-12-09

Why we build this, for whom, and what we bet on. It changes rarely. The order
of work is in `roadmap.md`. Claims are labeled: fact (with a source in
`research/`), hypothesis (to be tested) or decision (made by the owner).

## What we build
A job board for the Polish market. It is not tied to one field, and the first
public version covers IT. Employers pay to post jobs. Candidates search for
free. Decision.

## Who it is for
- Employers: Polish companies hiring IT people. The first target is software
  houses, outsourcing firms and mid-size companies, for whom a job ad that
  costs 1,000 to 2,000 PLN is a real cost. Hypothesis.
- Candidates: IT professionals in Poland who want pay shown on every job and
  to hear about new jobs quickly. Hypothesis.

## What we know
Facts, from `research/market.md`, `supply.md` and `seo.md`:
- The independent IT board justjoin.it has list prices of 1,070, 1,570 and
  1,970 PLN for a 30-day ad, with the first ad per company at 1 PLN until
  28 February 2027.
- Grupa Pracuj owns pracuj.pl and theprotocol.it and agreed to buy No Fluff
  Jobs in July 2026. That leaves few independent IT boards.
- solid.jobs states that all its offers have pay ranges. justjoin.it does not
  require them.
- Every competitor checked publishes Google job markup. It is table stakes.
- Copying other boards' postings carries high legal risk.

## What we bet on
Hypotheses, each with a test. Numbers are set after the first month of data.

| ID | Hypothesis | Test |
|----|------------|------|
| H1 | Employers add us at about a tenth of the incumbents' price | Second posting by free employers, and their answer when shown a price |
| H2 | Candidates return for complete pay information | Share of postings with a pay range, apply clicks per posting |
| H3 | Instant alerts bring candidates back | Alert subscribers, open and click rates |
| H4 | A faster, friendlier site wins candidates | Page speed and clicks to apply, measured against a baseline |
| H5 | Google can deliver most candidate traffic | Organic visits in Search Console, week on week |
| H6 | A free first period gets enough employers | Verified employers with a live job |

H3 rests on an unverified premise: that competitors send alerts slowly. It is
the owner's observation about justjoin.it and was not checked. H4 is the
weakest claim and is not a selling point until measured.

## Positioning
Decision (proposed): lead with price for employers, backed by two promises to
candidates: complete pay information and alerts as soon as a job is
published.

## Principles
- Field independence: the category and the posting fields that belong to a
  field of work (for example technology for IT) are data, not code. IT is
  the first field of work. Categories form one tree whose roots are fields
  of work (per 0016, `design/categories.md`).
- Pay information on every posting: tentative yes. Decide after backlog
  entry 21 is resolved.
- Verified employers only. At first the owner reviews each employer by hand.
  Decision. Details in `research/verification.md`.
- Applying leaves the site first: the candidate follows the employer's link
  or email, and we store no CVs. Decision.
- Free for verified employers at launch, paid later. Decision. The end of
  the free period is stated up front.

## Not doing
- Scraping other boards for postings.
- Chat between everyone. Only employer to candidate after an application, and
  only later.
- AI features, for now.
- CV storage and on-site applications in the first version.
- A freelance and small jobs marketplace in the first version.
- Fees from candidates, and recruiting services such as placement or
  headhunting.
- The medicine and veterinary fields of work in the first version. The
  design only keeps them possible.
- Reviews of companies. A possible later idea about the application process
  only.

## Risks
1. Cold start: a new board has no brand and no traffic, and employers post
   where candidates are. Answer: the owner's contacts, a closed beta, a free
   period, and search-friendly pages.
2. The end of the free period: employers who came for free may leave.
3. Legal unknowns: pay transparency and e-invoicing (entry 21), outreach
   (entry 23), the public jobs database (CBOP), and employer data retention.
4. Incumbents may cut prices or copy the alerts.
5. One operator: moderation and support load grow with supply.
6. The name Pracujta is a working one. Renaming after launch loses search
   standing.

## Success measures
What we watch. The numbers and a review date are set once there is a
baseline.
- Live postings, and the share with a pay range.
- Employers who post a second time without being asked.
- Organic visits from Google.
- Apply clicks per posting.
- Alert subscribers and how many open and click.
- Employers who agree to pay when the free period ends.

## Open questions
- Does the owner have a registered business? The GUS register key needs one,
  and so do the terms, GDPR and invoices.
- The brand name and the domain.
- Is the pay range mandatory? Depends on entry 21.
- How many live postings are enough to open to candidates.
- Whether competitors really send slow alerts. Needs an account to test.
- Which fields of work follow IT, and their seed (backlog entry 68).
