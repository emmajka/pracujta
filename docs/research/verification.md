# Employer verification

- Scope: global
- Last checked: 2026-12-20

How to check that an employer is a real company, and which Polish registers
can help. Confidence labels are explained in `README.md`.

## Direction
Agreed on 2026-12-09, details to be settled when the employer account is
built. Verification has three layers:
1. Automatic checks on the registration request: the tax number (NIP) is
   valid and the company is active, the contact email is on the company's
   own domain and confirmed with a link, and the website matches it.
2. A manual review by the owner, once per employer.
3. Trust levels after approval: `new`, `verified`, `trusted`. Postings of a
   new employer wait in `pending review`. A trusted employer posts without
   review.

Agencies that post for clients need a separate "on behalf of" field. Google's
policy forbids markup for an organization without authorization, so the
hiring organization must be the real client (see `seo.md`).

## Registers
| Register | Access | Confidence |
|----------|--------|------------|
| GUS REGON | free, key by email, commercial entities eligible | verified |
| CEIDG data warehouse | free, account and request, sole proprietors | verified |
| VAT taxpayer list | public API reference, terms not stated | partly secondary |
| KRS | no public API confirmed | unverified |

### GUS REGON (BIR1)
- The service gives data from the REGON register to government bodies and to
  commercial entities, free of charge. It can search by REGON, NIP or KRS.
- A commercial entity gets a production key by emailing
  regon_bir@stat.gov.pl with its full name, REGON number, a contact person,
  phone numbers, the IP addresses it will call from and the expected number
  of queries a month.
- Not stated on the page: terms of use, data reuse limits, rate limits. They
  may be in the technical manual, which was not read.
- Source, read 2026-12-09: https://api.stat.gov.pl/Home/RegonApi?lang=en

### CEIDG data warehouse
- Any registered user may use it, and the data is free. It holds sole
  proprietors registered in CEIDG. Nothing on the pages covers companies, so
  limited liability companies are inferred to be outside it.
- Access needs an account on biznes.gov.pl (login through the national
  trusted profile), an access request on dane.biznes.gov.pl, and then an
  email with the API key.
- Not stated on the pages read: rate limits, reuse terms, the time to
  approval. The integrator documentation was not read.
- Sources, read 2026-12-09: https://dane.biznes.gov.pl/ and
  https://akademia.biznes.gov.pl/hurtownia-danych-instrukcje-i-dokumentacja/

### VAT taxpayer list (Ministry of Finance)
- An API reference exists. It searches by NIP, REGON or bank account, with a
  required date, and up to 30 numbers at once. Example responses show the
  name, VAT status, REGON, KRS, addresses, representatives, partners and bank
  accounts.
- Not stated in what was read: whether it needs a key, whether it is free,
  rate limits, terms, commercial use. Part of the page was available only as
  a summary. A second page on podatki.gov.pl could not be read because it
  redirected in a loop.
- The responses include personal data of representatives and partners. Store
  only what the check needs.
- Source, read 2026-12-09: https://wl-api.mf.gov.pl/

### KRS
- https://api-krs.ms.gov.pl/ returned 404. The Ministry's page on electronic
  access describes only a web search form, by KRS number or name, and no API.
  One trade article says API access is limited to public bodies and similar
  entities (secondary, not confirmed).
- Until proven otherwise, KRS is a manual lookup.
  https://www.gov.pl/web/sprawiedliwosc/elektroniczny-dostep-do-krajowego-rejestru-sadowego

## Per-employer state at other boards
Read on 2026-12-20. What a board keeps about each employer, and how a
store of such properties can go wrong.
- Indeed (verified, its help pages): a new employer can create jobs, but
  they do not go live until the account is verified. Accepted documents
  include a utility bill, a government certificate, a tax permit or licence,
  an insurance document and a lease. Where a public business register
  exists, a public document alone is not enough. A disabled account has an
  appeal page. A user added by the administrator of a verified company needs
  no separate check.
  https://au.indeed.com/help/employers/articles/verification-center-document-verification-requests
- Indeed, free posts (verified): a new post waits for a Trust and Safety
  review before it shows in search, and a free post is visible for up to 120
  days, then needs sponsoring. The free-post limit page was not read. A
  regional guide says three free jobs a month (secondary, unverified).
  https://ae.indeed.com/help/employers/articles/205846516?co=AE&hl=en
- LinkedIn (verified): one free post active at a time per member, and a
  limited number in 30 days, with no number given. A free post is active for
  up to 14 days, then paused, and closes after 30 days unless promoted. It
  carries an application limit, typically 10 to 30. It must be tied to a
  company page. https://www.linkedin.com/help/linkedin/answer/a522384
- JBoard and WP Job Portal, job board software (verified, their own docs):
  moderation is a global setting. JBoard has four modes, one of them "each
  employer's first job needs approval, later ones do not". WP Job Portal has
  one toggle for jobs and one for companies, with the statuses approved and
  rejected. Neither page names a stored per-employer flag, a precedence rule
  or a change log. https://help.jboard.io/en/article/how-to-moderate-new-job-postings-6owxo/
  and https://docs.wpjobportal.com/admin/companies/approving-companies/
- Handshake (secondary, from search summaries, both help pages returned 403):
  auto-approval is offered for an employer after several manual approvals,
  and global criteria do not replace a permission set for one employer.

How a key-value store of settings goes wrong:
- EDB (vendor of PostgreSQL products, 2020, about JSON but the same point):
  no `CHECK`, enum or domain on values inside a blob, and an attribute table
  needs a self-join per attribute.
  https://www.enterprisedb.com/index.php/blog/postgresql-anti-patterns-unnecessary-jsonhstore-dynamic-columns
- 10up (WordPress agency, 2017): the `wp_options` table grew to 38,654 rows
  and its main query took 52.66 ms, against 1.4 ms at 528 rows. Stale
  options from removed plugins were a cause. It advises under 500 rows.
  Our reading, not verified: that table is loaded whole on every request,
  and ours would be read by primary key for one employer.
  https://10up.com/blog/2017/wp-options-table/
- Checkly (company blog, 2019, updated 2024): limits are columns on the
  account row and usage is counted live. It describes no override on top of
  a plan default. https://www.checklyhq.com/blog/how-we-manage-plans-features-in-our-saas-app/
- PostgreSQL documentation, JSON types (verified): the structure of a JSON
  value is typically not enforced. Our reading: the same gap exists for a
  `text` value, so the application must hold the types.
  https://www.postgresql.org/docs/current/datatype-json.html

## What this means
Proposals only. The idea is in `../ideas/employer-properties.md`.
- Every source keeps a global default and, at most, an exception per
  employer. A per-employer value that overrides a default fits that.
- Verification has two outputs, a state (what was checked, by whom, when)
  and a level (what the employer may do). Only the level is a property.
- An automatic NIP check is feasible with GUS REGON, probably also with the
  VAT list. KRS lookups stay manual.
- A commercial entity needs a REGON number to request the GUS key. The owner
  needs a registered business before applying. This is also needed for the
  terms, GDPR and invoices.
- Lead times for the keys are unknown.

## Not verified
- KRS API existence and eligibility.
- The VAT list's terms, limits and cost.
- CEIDG and GUS limits and reuse terms, and the time to approval.
- What evidence we may keep about an employer, for how long, on what GDPR
  basis. Foreign companies without a NIP. Rejections and appeals.
- Cybertec's article on attribute tables (HTTP 403), and Handshake's own
  help pages.
- Any Polish board's per-employer limits, levels or approval rules.
- Indeed's free-post limit page, and whether any board logs a change of an
  employer's level.
