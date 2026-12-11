# Job posting fields

- Status: not built
- Scope: global
- Date: 2026-12-11

Which fields a job posting has, and how they reach Google. Part of the epic
`../epics/job-posting-lifecycle.md`. Nothing here is built: the API stores a
title only. Each item is marked `owner` (decided by the owner on 2026-12-11),
`proposed` (a recommendation, not confirmed) or `open`.

## Basis
- Rule (owner): the structured fields are limited to what the search result
  card of a job board shows. The cards of five boards were read on
  2026-12-11 (`../research/market.md`).
- Two things are needed that no card shows: the description and a way to
  apply. Google requires both (`../research/seo.md`), and applying leaves
  our site (`../vision.md`).

## Fields the employer enters
| Field | Rule |
|-------|------|
| Title | The job title only, with no job codes, addresses, salaries or company names, as Google asks. The existing limit of 200 characters stays. Code cannot detect a job code reliably, so the form hint and the review catch it. (owner) |
| Company name | Plain text for now. It becomes a link to the employer when that module exists. (proposed) |
| Locations | 1 to 10. Each is a city and a country, and fuller addresses are open. (owner: the cap of 10. proposed: the rest) |
| Work model | Remote, hybrid or office. Remote means fully remote. Whether one posting may carry several values is open (theprotocol.it allows several). (proposed) |
| Remote eligibility | Open. For a remote posting, the countries where the applicant may live: Poland, the EU or anywhere. Google needs at least one country. |
| Contract options | One or more. Each has a contract type and its own pay, so a candidate sees every pay on the card. The list of contract types is open. (owner) |
| Pay | Mandatory for every contract option. The minimum is mandatory and the maximum is optional. It has a currency and a period (hour, month, year and so on). Whether the gross or net basis is entered or follows from the contract type is open (question 8). (owner: mandatory, and the minimum mandatory. proposed: the rest) |
| Seniority | One value from a small fixed list. The boards read on 2026-12-11 use four to six levels. The values are open. (proposed) |
| Work time | Full time or part time. (proposed) |
| Skills | Up to about 10, picked from a normalized list, so that "golang" and "go" are one tag. The list is data, not code (`../vision.md`). The limit and the list are open. (proposed) |
| Description | Required, plain text for now. The page shows it as paragraphs, and the markup carries it as `<p>` elements. For a remote job it must say so, as Google asks. (owner: required, plain text for now. proposed: the `<p>` markup) |
| How to apply | A link or an email, required. (proposed) |

The description is a placeholder to improve. We will come back to decide its
format and editor (backlog entry 26). It stays required, because Google
rejects a posting without a complete description.

## Set by the system
The public ID, the status, `published_at` and `expires_at`. The labels "new"
and "days left" are computed from the dates, not entered.

## Locations (owner)
- A posting counts once, however many locations it has. Lists and counters
  count postings, never locations. Whether extra locations cost more is open
  (question 9).
- Locations are not what makes a posting unique. An employer who wants
  different groups of locations (A, B and C, and then D and E) creates a
  separate posting for each group.
- Reason: justjoin.it counts each location as an offer. In the three
  categories checked, its counter equals the number of locations, for example
  45 for 12 real offers in Scala (`../research/market.md`). We will not do
  that.
- One public URL per posting, as Google's guide describes several locations
  in one page. City queries are served by place landing pages
  (`../research/seo.md`). (proposed)

## Markup for Google (proposed)
The markup is generated from these fields and is not shown on the page. It
translates our labels and adds no facts, because Google requires everything
in the markup to be visible on the page (`../research/seo.md`).

| Ours | Google |
|------|--------|
| Title | `title` |
| Company name | `hiringOrganization` |
| Locations | one `jobLocation` entry per location |
| Remote | `jobLocationType` `TELECOMMUTE` with `applicantLocationRequirements`. Hybrid and office never carry it. The description must also say that the job is 100% remote and where applicants may live. |
| Pay | `baseSalary`, one per posting. Which contract option feeds it, and the conversion to `HOUR`, `DAY`, `WEEK`, `MONTH` or `YEAR`, are open. |
| Contract type and work time | `employmentType`, several values allowed. UoP full time is `FULL_TIME`, B2B is `CONTRACTOR`, part time is `PART_TIME`, an internship is `INTERN`. Mandate and specific-task contracts are open (`CONTRACTOR` or `OTHER`). |
| Description | `description`, as paragraphs |
| `published_at`, `expires_at` | `datePosted`, `validThrough` |

## Not now
- The company logo, because it needs file storage.
- "Live status", the application tracker of justjoin.it. It needs on-site
  applications, which are out of the first version.
- "Quick apply", "start ASAP", paid highlights and office days per week.
- A stored summary. A teaser can be cut from the description.
- Language, soft skills and requirements, which some boards use as filters.

## Open questions
1. A pay sanity rule, so that a mandatory field is not filled with a
   placeholder, for example a limit on the maximum against the minimum.
2. Whether Google accepts a salary with a minimum only. It is not verified,
   and the Rich Results Test needs a public page.
3. Whether the law allows a one-sided pay range (backlog entry 21).
4. Contract types, seniority values, the skills list and the limit of skills.
5. Whether a posting may have several work models.
6. Remote eligibility, as above.
7. The format of the description and how an employer edits it.
8. Whether the gross or net basis of pay is entered, or follows from the
   contract type, as at justjoin.it (gross for UoP, net plus VAT for B2B).
9. Whether extra locations are priced, as an add-on (backlog entry 36 and
   epic question 18).

## Related
Backlog entries 1, 26 and 42, `../research/seo.md`,
`../research/market.md`, `job-posting-storage.md`.
