# Employer verification

- Scope: global
- Last checked: 2026-12-09

How to check that an employer is a real company, and which Polish registers
can help. Confidence labels are explained in `market.md`.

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

## What this means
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
