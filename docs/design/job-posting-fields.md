# Job posting fields

- Status: in progress
- Scope: global
- Date: 2026-12-11

Which fields a job posting has, and how they reach Google. Part of the epic
`../epics/job-posting-lifecycle.md`. The domain checks some of these fields
(see "Checked by the domain"), but the API stores a title only. Each item is
marked `owner` (decided or agreed by the owner on
2026-12-11), `proposed` (a recommendation, not confirmed) or `open`. The
search service reads these fields (`search-service-contract.md`), so a change
here is a change there.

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
| Company name | A temporary stand-in: text typed by the employer, so postings can be tried before accounts exist. Once they exist, it comes from the employer that the signed-in member acts for, never from the request (backlog entry 49). Required at submit because Google requires the hiring organization. (owner, 2026-12-14: the stand-in and taking it from the account. proposed: the submit rule) |
| Locations | 1 to 10, and at least one is required at submit unless remote is the only work model. Google requires a job location, except for a remote job that says where applicants may live. Each is a city and a country, and fuller addresses are open. (owner: the cap of 10. proposed: the rest) |
| Work model | One or more of remote, hybrid and office, and at least one is required at submit. Each listed model is an option the candidate may choose. Remote means the employee may work 100% remotely. (owner: several allowed. proposed: the rest) |
| Hybrid attendance | Required at submit when hybrid is chosen: a number of office days and a period, week or month, or "to be agreed". Search normalizes to a weekly equivalent, so 2 per month is half a day a week. "To be agreed" is shown but not searchable. (owner: the idea. proposed: the rules) |
| Remote scope | Required at submit when remote is chosen: a list of countries where the applicant may live, or a worldwide flag. The form may offer shortcuts such as "EU", expanded to countries when saved. (owner: the idea. proposed: the rules) |
| Contract options | One or more, and at least one is required at submit. Each has a contract type and its own pay, so a candidate sees every pay on the card. (owner) |
| Pay | Required at submit for every contract option. The minimum is mandatory and the maximum is optional. The employer enters the currency and the period (hour, day, week, month or year). Gross or net defaults from the contract type (gross for UoP, net plus VAT for B2B) and is asked for the other types. (owner: mandatory, the minimum, the period entered by the employer. proposed: the rest) |
| Seniority | Exactly one of five levels, required at submit: intern, junior, mid, senior, lead or manager. A posting is for one role at one level, and an employer who hires at several levels posts separately. This keeps search and filters clear and stops merged "junior to principal" postings that would reduce the number of postings. justjoin.it also stores one level per offer, and pracuj.pl allows several (`../research/market.md`). (owner) |
| Work time | One of full time or part time, required at submit. The form pre-selects full time. A posting has one, because pay is set per contract option, so with both, a monthly figure would not say which it is for. An employer who offers both posts twice. Allowing both would suit hourly rates, and Google's markup allows it. (owner, 2026-12-14: one value. proposed: the rest) |
| Skills | At least one is required at submit, up to 10, picked from a normalized list, so that "golang" and "go" are one tag. They keep the order the employer gave. (owner: the order idea. proposed: the limit of 10, the minimum of one and the list) |
| Description | Required at submit, plain text for now. The page shows it as paragraphs, and the markup carries it as `<p>` elements. For a remote job it must say so and say where applicants may live, as Google asks. (owner: required, plain text for now. proposed: the `<p>` markup) |
| How to apply | Where the Apply button leads: an `https` page, such as the employer's own form, or an email address. The candidate applies outside our site and we receive no application, so this is not a quick apply. Required at submit, because Google rejects a job with no way to apply. (proposed) |

The description is a placeholder to improve. We will come back to decide its
format and editor (backlog entry 26). It stays required, because Google
rejects a posting without a complete description.

## Checked by the domain
`domain.NewDraft` applies these rules. The API passes only the title to it for
now (backlog entry 47).

| Field | Rule |
|-------|------|
| Title | Required, at most 200, one line, no control characters. Backlog entry 4 lists the gaps. |
| Company name | At most 200, one line, no control characters. |
| Description | At most 20,000. Line breaks and tabs are the only control characters allowed. |
| How to apply | The type is `link` or `email`. A link is `https`, at most 2,048, with a host name, a port from 1 to 65535 if any, and no spaces, `"`, `<`, `>` or user info. An email is one plain address with a host name, at most 254. |
| Work time | `full_time` or `part_time`. |
| Work model | `remote`, `hybrid` or `office`, at most three, no repeats. |
| Hybrid attendance | `schedule` with 1 to 4 days a week or 1 to 16 a month, or `agreed`. Refused unless the work models include `hybrid`, in a draft too. |

A host name has at least two labels made of letters, digits and hyphens. No
label starts or ends with a hyphen, and the last one has a letter. So IP
addresses, `localhost` and a trailing dot are refused.

For the frontend:
- Lengths count Unicode code points, after trimming. JavaScript's `length`
  counts UTF-16 units, so the two differ for most emoji.
- Text is kept as sent, apart from trimming, so a page must escape it.
- A `mailto:` link must percent-encode the address, because `?`, `&` and `%`
  mean something else there
  (https://www.rfc-editor.org/rfc/rfc6068, read on 2026-12-14).

## Draft and submit
Create needs only the title. Every other field is optional and is checked when
present, so a draft may be incomplete (epic requirement 1). The rows marked
"required at submit" are checked when the posting is submitted, and the
submit reports the missing ones. What stays optional is the rest, such as the
pay maximum and the locations and skills beyond the first. The endpoints are
in `job-posting-api.md`.

## Set by the system
The public ID, the status, `published_at` and `expires_at`. The labels "new"
and "days left" are computed from the dates, not entered.

## Option lists and translations (proposed)
Per decision 0002, user-facing text is data. A set is code when the code
branches on its values, and data when it can change without a release, differ
per domain or country, or carry extra data such as a Google mapping.

| Set | Where | Why |
|-----|-------|-----|
| Posting status | code | The state machine is code. The database keeps `text` with a `CHECK`, as migration 00001 does. |
| Work model, work time | code | Code branches on them: the remote label, the Google mapping, search. |
| Pay period, pay basis, hybrid attendance period | code | They drive conversion and the weekly normalization. |
| Contract types | table | Specific to Polish law and may grow. A row holds the Google mapping and the default pay basis. |
| Seniority levels | table | Domain fields are data (`../vision.md`). Medicine may use other names. |
| Skills | table | Large and growing, with aliases and counts for search facets. |
| Categories and domains | table | Named as data in `../vision.md`. |
| Countries | table | Seeded from ISO 3166, with translated names. |

- Not PostgreSQL enums: the PostgreSQL documentation says existing values
  cannot be removed from an enum or reordered without recreating the type, and
  an enum carries no translations.
- Labels of a code set live in message catalog files embedded in the backend,
  keyed by the code. A check can verify that every code has a label in every
  supported language. Labels of a table set live in a translations table
  `(code, language, label)`, with a fallback to the default language. The
  backend needs both, because alert emails and the markup are built there.
- Adding a value to a code set is a migration of the `CHECK` plus a release.
  Adding one to a table set is data.
- Labels for the mandate and specific-task contract types need a human
  review. justjoin.it uses "Mandate contract" and "Specific-task contract".
- Contract types (owner): B2B, permanent (UoP), mandate contract,
  specific-task contract and internship.

## Skills
- A posting's skills are rows of posting, skill and position. The order is
  the employer's order and the card shows as many as fit, with a "+N"
  counter. All of them are in the page HTML and are cut by CSS.
- Changing the order of a live posting is free (owner). It needs no snapshot,
  review or edit cap, and order must never be a ranking factor. Changing the
  set of skills follows the rules for edits of a live posting
  (`../epics/job-posting-lifecycle.md`, questions 1 and 11).
- Per-skill level and required or nice-to-have: deferred (owner). Seniority
  covers the search need. Both can be added later with a nullable column.
  justjoin.it stores a level from 1 to 5 per skill (`../research/market.md`).
- When a candidate filters by a skill that the card hides, the card should
  show the matched skills first. A later improvement.

## Locations (owner)
- A posting counts once, however many locations it has. Lists and counters
  count postings, never locations. Whether extra locations cost more is open
  (question 5).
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
- The work model is per posting, not per location. If the offices work
  differently, the employer posts separately. (proposed)

## Remote and hybrid in search (proposed)
- A posting with models remote and hybrid, remote scope Poland and offices
  in Warsaw and Krakow matches both "remote in Poland" and "hybrid in
  Krakow".
- A candidate who filters "remote" sees only postings whose remote scope
  includes their country. This is a hypothesis that candidates value it.
  Whether competitors do it was not checked.
- Hybrid frequency is searchable through the weekly equivalent. The
  competitors read on 2026-12-11 show it per week only
  (`../research/market.md`).

## Markup for Google (proposed)
The markup is generated from these fields and is not shown on the page. It
translates our labels and adds no facts, because Google requires everything
in the markup to be visible on the page (`../research/seo.md`).

| Ours | Google |
|------|--------|
| Title | `title` |
| Company name | `hiringOrganization` |
| Locations | one `jobLocation` entry per location |
| Remote | Any posting that includes the remote model carries `jobLocationType` `TELECOMMUTE`, with `applicantLocationRequirements` as a list of countries, and keeps its `jobLocation` entries when it also has offices. Google's examples allow both. Hybrid alone and office alone never carry it. The description must also say that the job can be 100% remote and where applicants may live. The worldwide flag has no documented form. |
| Pay | `baseSalary`, one per posting, taken from the first contract option shown on the page. The conversion to `HOUR`, `DAY`, `WEEK`, `MONTH` or `YEAR` is open. A computed figure never goes into the markup, because Google asks for the employer's actual figure. |
| Contract type and work time | `employmentType`, several values allowed. Work time gives `FULL_TIME` or `PART_TIME`. The contract type adds its own value: B2B is `CONTRACTOR`, an internship is `INTERN`, and UoP adds nothing. Mandate and specific-task contracts map to `CONTRACTOR`, not verified. |
| Description | `description`, as paragraphs |
| `published_at`, `expires_at` | `datePosted`, `validThrough` |

## Implementation notes (proposed)
- Money is held as `int64` minor units with two decimals, so no float rounding
  occurs and no library is needed. The API takes decimal strings, as the
  create request does today. Currencies with another number of decimals are
  not supported for now.
- A code from a table (contract type, seniority, country, skill) is checked by
  the use case through an outbound port, because the domain does no I/O. An
  unknown code is the error `unknown_value`.
- In validation errors, a field inside a list is written like `pay[0].min`.
- The new columns are nullable, because a draft may be incomplete and the old
  app version must keep working during a rollout (`api/CLAUDE.md`).

## Not now
- The posting's own language, and translated versions of a posting. See
  `../ideas/posting-language-and-translations.md`.
- The company logo, because it needs file storage.
- "Live status", the application tracker of justjoin.it. It needs on-site
  applications, which are out of the first version.
- "Quick apply", "start ASAP" and paid highlights.
- A stored summary. A teaser can be cut from the description.
- Language, soft skills and requirements, which some boards use as filters.
- A pay calculator for the candidate (`../ideas/pay-calculator.md`).

## Open questions
1. A pay sanity rule, so that a mandatory field is not filled with a
   placeholder. A first guess is a minimum above zero and a maximum of at
   most 3 times the minimum. The 3 is a guess to tune on real data.
2. Whether Google accepts a salary with a minimum only. It is not verified,
   and the Rich Results Test needs a public page.
3. Whether the law allows a one-sided pay range (backlog entry 21).
4. The format of the description and how an employer edits it.
5. Whether extra locations are priced, as an add-on (backlog entry 36 and
   epic question 18).
6. The default language for label fallback, and who reviews the labels.
7. Whether Google accepts a country group such as the EU expanded to
   countries, and whether a worldwide posting can be expressed.
8. Whether a new contract type needs code for its pay basis handling, and the
   conversion of pay to Google's units.
9. The skills list: who curates it, and how an employer suggests a missing
   skill.

## Related
Backlog entries 1, 26, 42 and 47, `../research/seo.md`,
`../research/market.md`, `job-posting-storage.md`, `job-posting-api.md`,
`search-service-contract.md`, `../ideas/pay-calculator.md`,
`../ideas/posting-language-and-translations.md`.
