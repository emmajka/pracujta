# Roadmap

- Status: draft
- Scope: global
- Date: 2026-12-09

The order of work, as milestones with exit checks. No dates. The reasons are
in `vision.md`. Epic files are written when an epic is next (see
`workflow.md`). Until then, the epic names below are the working list.

## Where we are
The API can create a job posting as a draft, with a title only
(`POST /api/v1/jobs`). There is no authentication, no way to edit or list
postings, no web client, no deployment.

## M1. Closed beta
Invited employers post jobs that the public can see. The owner reviews every
employer by hand.
- Employer account and verification: a registration request, automatic
  checks, manual review, trust levels.
- Job posting lifecycle: create, edit, close, expire, with `pending review`.
  Required fields include company, location or remote, pay range and expiry.
- Public job pages with Google job markup and correct expiry.
- Admin: a review queue for registration requests and postings.
- Authentication, idempotent create (entries 12 and 2), deploy, CI, backups,
  monitoring (entry 11).

Exit check: invited employers can register, get approved, post and close a
job, and the job shows on a public page that Google accepts.

## M2. Public launch, free
Open to candidates once there are enough live postings. The number is set
with data from M1.
- Search and filters, company pages, place and category pages, sitemaps.
- Apply by the employer's link or email. Counters for views and apply clicks
  per posting, shown to the employer.
- Saved search with email alerts, double opt-in.
- Privacy policy, terms, cookie consent.
- A plan field on postings, set to "free launch", so billing can start later
  without a migration.

Exit check: a launch checklist (security, backups, monitoring, legal pages,
load test) is done and the legal questions of entries 21 and 23 are settled.

## M3. Monetization
Employers pay after the announced free period.
- Payments, invoices and e-invoicing, durations and renewals, refunds.
- Pricing, with a founding-employer price for early users.

Precondition: the legal facts in entry 21 are known, and a registered
business exists.
Exit check: the first paying employer, and an invoice that passes the
current rules.

## Later
The larger items have an idea file in `ideas/`. The small ones get one when
picked up. Each becomes an epic when picked up.
- Candidate applications on the site, with CV storage.
- Employer to candidate chat after an application.
- Candidate profiles.
- Other domains: medicine, veterinary.
- Freelance and small jobs.
- A rating of the application process, not of companies.
- Employer-authorized import and feeds from applicant tracking systems.
- Web push alerts, several users per employer, employer analytics beyond
  counters.

## Working list of epics
In the order I would take them. Not yet written as epic files.
1. Employer account and verification.
2. Job posting lifecycle.
3. Admin and moderation.
4. Public job pages and search.
5. Apply links and employer counters.
6. Alerts.
7. Production readiness: a checklist, not an epic.
8. Payments.

## Open items that gate the roadmap
- Backlog entry 21: pay transparency and e-invoicing rules.
- Backlog entry 23: legal advice on outreach.
- A registered business, and the GUS register key.
- The brand name and domain.
