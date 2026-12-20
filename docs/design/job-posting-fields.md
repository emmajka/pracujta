# Job posting fields

- Status: in progress
- Scope: global
- Date: 2026-12-11

Which fields a job posting has, and how they reach Google. Part of the epic
`../epics/job-posting-lifecycle.md`. The domain checks some of these fields
(see "Checked by the domain"), but the API stores only the title, company
name, description, how to apply, work time, seniority, locations, contract
options with pay, skills and one category. Each item is marked `owner` (decided or agreed by the owner,
on 2026-12-11 unless another date is given), `proposed` (a recommendation,
not confirmed) or `open`. The search service reads these fields
(`search-service-contract.md`), so a change here is a change there.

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
| Employer | The employer that posts the job, sent as its public ID in `employerId` and required at create. The name is looked up in the employers module and never copied (`employers.md`, decision 0017). It is required at create, so submit has no rule for it. Google requires the hiring organization, which the employer provides. (owner, 2026-12-19) |
| Locations | The sites where the job has an office or hybrid work, up to 10, where a site is a city with an optional street address. Each site has one or more work options: office, hybrid or office access. Several offices in one city are allowed, with different street addresses. At least one site or remote area is required at submit. Google requires a job location, except for a remote job that says where applicants may live. A city is picked from a list, never typed, and its country follows from it. The street address is optional text of up to 200 characters on one line, and the city is always public, so an employer may leave the address out. Storage and codes: `locations.md`. (owner: the cap of 10. owner, 2026-12-14: the choice per city and the list. owner, 2026-12-15: several offices in one city. proposed: the street address and the rest) |
| Work model | Remote, hybrid and office, and a trial value, office access: a voluntary office for a remote job (`locations.md`). Office, hybrid and office access are chosen per site, and any remote area makes the posting remote, so the employer enters no separate list. Each is an option the candidate may choose. Remote means the employee may work 100% remotely. Office access needs a remote area. At least one site or remote area is required at submit. (owner: several allowed. owner, 2026-12-14: per city. proposed: office access and the rest) |
| Hybrid attendance | Per hybrid site: a number of office days, or a range such as 1 to 2, and a period, week or month, or "to be agreed". The form makes the employer pick one of them. The API cannot tell a chosen "to be agreed" from a blank, so it accepts a hybrid site without days at submit. Both ends of a range stay within 1 to 4 days a week or 1 to 16 a month, and the maximum is above the minimum. Search normalizes to a weekly equivalent, so 2 per month is half a day a week. "To be agreed" is shown but not searchable. Empty days mean "to be agreed", with no separate type. (owner: the idea. owner, 2026-12-14: per city, ranges and no type. proposed: the rest) |
| Remote areas | Where the applicant may live while working remotely: countries, groups such as the EU or Europe, proposed ones such as EMEA (with no member list yet), or worldwide, the group of all countries, which stands alone. Up to 50 entries. A group is kept as picked, so the page says "EU", and is expanded to countries when sent to search and Google. There are no exclusions: the form can start from a group's countries and let the employer untick some. (owner: the idea. owner, 2026-12-14: groups kept as picked, no exclusions, the limit of 50. proposed: the rest) |
| Contract options | One or more, and at least one is required at submit. Each has a contract type and its own pay, so a candidate sees every pay on the card. A draft may have none. A posting has at most one option per contract type, so the number of types limits the count. The options keep the order the employer gives, kept in a position so a later screen can reorder them. (owner. owner, 2026-12-17: one per type, order kept and changeable, no limit besides the types) |
| Pay | Optional for each contract option, and whole when given: a minimum, a maximum, a currency, a period (hour, day, week, month or year) and a basis (gross or net). No pay means undisclosed. The maximum is required and not below the minimum, so equal values mean an exact amount and the page shows "exact amount". The minimum is above zero, with two decimals at most, and both are below a ceiling. There is no ratio between them for now. The form may default the basis from the contract type (gross for employment, net for B2B) and asks for it for the other types. Polish law lets the employer give an amount or a range, and the duty is the employer's, not the ad's (`../research/pay-transparency.md`). (owner, 2026-12-17: optional, all or nothing, the maximum required, equal values exact, no ratio. proposed: the ceiling and the form default) |
| Seniority | Exactly one of six levels, required at submit: intern, junior, mid, senior, lead or manager. Lead and manager are separate levels. A posting is for one role at one level, and an employer who hires at several levels posts separately. This keeps search and filters clear and stops merged "junior to principal" postings that would reduce the number of postings. justjoin.it also stores one level per offer, and pracuj.pl allows several (`../research/market.md`). (owner. owner, 2026-12-16: six levels, with lead and manager apart) |
| Work time | One of full time or part time, required at submit. The form pre-selects full time. A posting has one, because pay is set per contract option, so with both, a monthly figure would not say which it is for. An employer who offers both posts twice. Allowing both would suit hourly rates, and Google's markup allows it. (owner, 2026-12-14: one value. proposed: the rest) |
| Skills | At least one is required at submit, up to 20, picked from a normalized list, so that "golang" and "go" are one tag. They keep the order the employer gave. (owner: the order idea, and the limit of 20, 2026-12-17. owner, 2026-12-20: the minimum of one. proposed: the list) |
| Category | One is required at submit: a leaf of the category tree, picked from a list. The field of work, such as IT, follows from it, so the request carries no field. Tree and rules: `categories.md`. (owner, 2026-12-18) |
| Description | Required at submit, plain text for now. The page shows it as paragraphs, and the markup carries it as `<p>` elements. For a remote job it must say so and say where applicants may live, as Google asks. (owner: required, plain text for now. proposed: the `<p>` markup) |
| How to apply | Where the Apply button leads: an `https` page, such as the employer's own form, or an email address. The candidate applies outside our site and we receive no application, so this is not a quick apply. Required at submit, because Google rejects a job with no way to apply. (proposed) |

The description is a placeholder to improve. We will come back to decide its
format and editor (backlog entry 26). It stays required, because Google
rejects a posting without a complete description.

## Checked by the domain
`domain.NewDraft` applies these rules. The API passes the title, employer ID,
description, how to apply, work time, seniority, locations, contract options
skills and categories to it. For locations it also takes the type of each place
code, for skills the set of codes that exist, and for categories whether each
code is a leaf.

| Field | Rule |
|-------|------|
| Title | Required, at most 200, one line. The text rules below apply. |
| Employer ID | Required, at most 64, one line, and the public ID of an employer that exists (`unknown_value`). The text rules below apply. |
| Description | At most 20,000. Line feeds, carriage returns and tabs are the only control characters allowed. The text rules below apply. |
| How to apply | The type is `link` or `email`. A link is `https`, at most 2,048, with a host name, a port from 1 to 65535 if any, and no spaces, `"`, `<`, `>` or user info. An email is one plain address with a host name, at most 254. Neither may hold a format character, such as U+200B or U+202E, or U+FFFD (`invalid_characters`). |
| Work time | `full_time` or `part_time`. |
| Seniority | `intern`, `junior`, `mid`, `senior`, `lead` or `manager`. |
| Locations | At most 80 rows, of which at most 10 sites (a city and a street) and 50 remote rows. A row has a code (at most 32 characters, no control characters), a work model (`office`, `hybrid`, `remote` or `office_access`), an optional street of at most 200 characters on one line (the text rules below apply), and for `hybrid` an optional attendance: minimum days, optional maximum days above it, and `week` or `month`, within 1 to 4 days a week or 1 to 16 a month. No attendance means "to be agreed". A city is needed for office, hybrid and office access, and a country or a group for remote. Refused: a repeated row, the world with another remote row, and office access without a remote row. Details: `locations.md`. |
| Contract options | At most 5, one per type, in the order sent. A type is `b2b`, `employment`, `mandate`, `specific_task` or `internship`. Pay is optional, and when given it needs a min, a max, a currency (`PLN`, `EUR`, `USD`, `GBP` or `CHF`), a period (`hour`, `day`, `week`, `month` or `year`) and a basis (`gross` or `net`). Amounts are plain decimals with at most two places, above 0 and up to 100,000,000.00 (a guess), and the max is not below the min. The domain holds them as `int64` minor units. |
| Skills | At most 20 codes, in the order sent, each code once. A code is a lowercase slug: ASCII letters and digits in groups joined by single dashes, at most 64 characters, such as `dotnet` or `apache-spark`. Each item is judged on its own: `required` (empty), `too_long` (over 64 characters), `invalid_characters` (a control character or invalid UTF-8), `invalid_format` (not a slug, such as `Java`), `unknown_value` (not in the skills list) or `duplicate` (a repeat). A list over 20 gets one `too_long` on `skills`. Display names such as `.NET` are names, not codes (backlog entry 64). |
| Categories | At most 1 code, a lowercase slug of at most 64 characters, such as `backend`. Errors at `categories[0]`: `required` (empty), `too_long` (over 64 characters), `invalid_characters`, `invalid_format` (not a slug), `unknown_value` (not in the tree) or `not_allowed` (it exists but is not a leaf, such as `it`). A list over 1 gets one `too_long` on `categories`. |

Text rules, for the title, employer ID, description and street address.
Text is trimmed first. Text with nothing visible, only spaces and format
characters such as U+200B or U+FEFF, counts as empty: `required` for the
title, absent for the others. These get `invalid_characters`: control
characters (the description allows line feeds, carriage returns and tabs),
invalid UTF-8, U+FFFD (which JSON decoding writes for bytes that were not
valid UTF-8), U+2028 and U+2029, direction controls (U+061C, U+200E, U+200F,
U+202A to U+202E and U+2066 to U+2069) and tag characters (U+E0000 to
U+E007F). Other format characters, such as the zero-width joiner, are kept,
because emoji and some scripts need them. Letters that render blank, such as
U+3164 and U+2800, are not refused.

A host name has at least two labels made of letters, digits and hyphens. No
label starts or ends with a hyphen, and the last one has a letter. So IP
addresses, `localhost` and a trailing dot are refused.

For the frontend:
- Lengths count Unicode code points, after trimming. JavaScript's `length`
  counts UTF-16 units, so the two differ for most emoji.
- Text is kept as sent, apart from trimming, so a page must escape it.
- `invalid_characters` is also returned for direction controls, tag
  characters and U+2028 or U+2029 in the title, employer ID, description and
  street address, and now for `apply.value`, which never returned it before.
  A title of only invisible characters gets `required`.
- Errors on locations name the row, such as `locations[0].code` and
  `locations[0].hybridAttendance.minDays`. A list that is too long gets one
  `locations` error.
- Contract options are sent as `contractOptions`. Amounts are decimal strings,
  never JSON numbers, which get a 400. Errors name the option and the field,
  such as `contractOptions[0].type` and `contractOptions[0].pay.max`. A list
  over 5 gets one `contractOptions` error.
- Skills are sent as `skills`, an array of up to 20 codes in the order the
  employer wants. Errors name the item, such as `skills[2]`, and a list over
  20 gets one `skills` error. The read response carries codes only, there are
  no names until entry 64 and no list to pick from until entry 58.
- The category is sent as `categories`, an array of at most one leaf code.
  Errors name the item, such as `categories[0]`, and a list over 1 gets one
  `categories` error. The read response carries the code only.
- A `mailto:` link must percent-encode the address, because `?`, `&` and `%`
  mean something else there
  (https://www.rfc-editor.org/rfc/rfc6068, read on 2026-12-14).

## Draft and submit
Create needs only the title and the employer. Every other field is optional
and is checked when present, so a draft may be incomplete (epic requirement
1). The rows marked "required at submit" are checked when the posting is
submitted, and the submit reports the missing ones. The endpoints are in
`job-posting-api.md`. (owner, 2026-12-20)

`JobPosting.ValidateForSubmit()` is one pure domain method. It returns a
`{field, code}` for each missing field, and only the code `required`, because
saved values passed their rules at create. The submit and any later screen
call the same method.

| Field | Reported at | Missing when |
|-------|-------------|--------------|
| Description | `description` | Not set, or only invisible text. |
| How to apply | `apply` | No type or no value. |
| Work time | `workTime` | Not set. |
| Seniority | `seniority` | Not set. |
| Locations | `locations` | No row at all: neither a site nor a remote area. |
| Contract options | `contractOptions` | No option. |
| Skills | `skills` | No skill. |
| Category | `categories` | No code. |

- A missing list is reported as a whole, at the list's own path, and never at
  an item such as `locations[0]`, because an item error means a row that was
  sent and is wrong. One error per field, whatever is missing inside it.
- Optional at submit: the pay of a contract option (all or nothing once
  given), the street address, and the days of a hybrid site ("to be agreed").
  The employer is required at create, so submit has no rule for it.
- Not checked by code: for a remote job, the description must say that the
  job is remote and where applicants may live, as Google asks. The reviewer
  checks it.
- Frontend impact: the 422 of submit is a new answer with `required` at these
  paths. It means the draft is saved and not submitted, unlike a 422 on
  create. The form needs one message per section, and no read of the posting.

## Set by the system
The public ID, the status, `published_at` and `expires_at`. The labels "new"
and "days left" are computed from the dates, not entered.

## Option lists and translations (proposed)
Per decision 0002, user-facing text is data. A set is code when the code
branches on its values, and data when it can change without a release, differ
per field of work or country, or carry extra data such as a Google mapping.

| Set | Where | Why |
|-----|-------|-----|
| Posting status | code | The state machine is code. The database keeps `text` with a `CHECK`, as migration 00001 does. |
| Work model, work time | code | Code branches on them: the remote label, the Google mapping, search. |
| Pay period, pay basis, hybrid attendance period | code | They drive conversion and the weekly normalization. |
| Seniority levels | code | A fixed list that the domain checks. An exception to the rule above. (owner, 2026-12-16) |
| Contract types | code | A fixed list that the domain checks, like seniority. The Google mapping and the default pay basis are code. (owner, 2026-12-17) |
| Skills | table | Large and growing, with aliases and counts for search facets. |
| Categories | table | One tree whose roots are fields of work (per 0016): `categories.md`. |
| Locations | table | Countries, groups such as the EU and the world, regions and cities, with translated names. A second table holds each group's members. Sources and codes: `locations.md`. |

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
- Contract types (owner): B2B, employment (permanent), mandate contract,
  specific-task contract and internship.
- The API and the URL carry codes such as `full_time`, never labels
  (proposed). Labels of code sets come from per-language catalog files, with
  plural forms where a label has a count. Places and skills keep names in
  tables. Sources: `../research/localization.md`.
- Currency: the domain holds the supported list (PLN, EUR, USD, GBP and CHF)
  and the column holds the three-letter code with a `CHECK` on the list, so
  a new currency needs a release and a migration. (owner, 2026-12-17: the
  domain list. owner, 2026-12-17, later: the `CHECK`, reversing the first
  decision of no `CHECK`)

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
- A skill that the employer already chose stays in the suggestions, marked
  "Already added" and greyed out, so it cannot be picked twice. It is not
  removed, so a word the employer knows, such as the alias `k8s` or
  `kubernetes`, never gives an empty list. The suggestion shows the skill's
  name and the alias that matched. The API still refuses a repeat with
  `duplicate`. (owner, 2026-12-17)

## Locations and remote areas
- A posting counts once, however many locations it has. Lists and counters
  count postings, never locations. Whether extra locations cost more is open
  (question 5). (owner)
- Locations are not what makes a posting unique. An employer who wants
  different groups of locations (A, B and C, and then D and E) creates a
  separate posting for each group. (owner)
- Reason: justjoin.it counts each location as an offer. In the three
  categories checked, its counter equals the number of locations, for example
  45 for 12 real offers in Scala (`../research/market.md`). We will not do
  that.
- One public URL per posting, as Google's guide describes several locations
  in one page. City queries are served by place landing pages
  (`../research/seo.md`). (proposed)
- Office and hybrid are chosen per city, so one posting can say: office in
  Warsaw, hybrid in Wroclaw, remote from Poland or Romania. Some employers
  require the office of a given city for their own reasons. This replaces
  the earlier proposal that the work model belongs to the posting, not to a
  location. (owner, 2026-12-14)
- One city may have several offices, such as one on A Street and one on B
  Street in Warsaw, each a site of its own. In a sample of the 500 newest
  offers at justjoin.it, 1 listed two sites in one city, so it looks rare,
  though the sample is not random (`../research/market.md`). Search by city
  does not change, because it matches the city and not the street. (owner,
  2026-12-15)
- One city may offer both office and hybrid. It means there is an office, the
  candidate may come every day, and only the hybrid days are required. It
  also lets the posting be found by people who want office work. (owner,
  2026-12-14)
- The risk of allowing both is a box ticked only to be found. So the form
  says "Office, every working day", which fits part-time work too, and the
  posting page says "office, or hybrid", so the promise is visible to
  candidates. (proposed)
- Pay is the same for every city and remote area. An employer whose pay
  differs by place posts separately. (proposed)

The create request takes them like this:
```json
"locations": [
  {"code": "gn-9002", "workModel": "office", "streetAddress": "A Street 1"},
  {"code": "gn-9002", "workModel": "hybrid", "streetAddress": "B Street 2",
   "hybridAttendance": {"minDays": 1, "maxDays": 2, "period": "week"}},
  {"code": "PL", "workModel": "remote"},
  {"code": "RO", "workModel": "remote"}
]
```
The codes are placeholders (`locations.md`). One entry is one work option, so
an office and hybrid work at one address are two entries. `maxDays` is left
out when the employer gives one number, and `hybridAttendance` is left out
or empty for "to be agreed".

## Cities and groups
- A city is identified by its GeoNames ID with the prefix `gn-`, which makes
  GeoNames our city list. (owner, 2026-12-14. proposed: the prefix)
- GeoNames data is under CC BY 4.0: commercial use is allowed and it asks for
  credit. Its city files are cut by population, from over 500 to over 15,000,
  or by administrative seat, and a separate file has names by language. Read
  on 2026-12-14:
  https://download.geonames.org/export/dump/readme.txt and
  https://www.geonames.org/export/.
- A group has a published list of members, such as the EU or the EEA. Boards
  also offer Europe, EMEA and APAC for remote jobs, so continents and
  subregions come from CLDR, and EMEA and APAC would be our own groups. A
  group may also hold cities, such as the Tri-City (Trójmiasto), which boards
  offer as a location (`../research/market.md`, `locations.md`). (proposed)
- The domain checks that a location code is present, at most 32 characters
  and free of control characters and invalid UTF-8. From the place types it
  is given, it also checks that the code exists and that the kind of place
  fits the work model. (proposed: the 32 is a guess)

## The add posting form (proposed)
- One card per site, a city with an optional street address, with two
  checkboxes: "Office, every working day" and "Hybrid". Ticking hybrid shows
  the days, one number or a range, or "to be agreed". An "add another
  address" action adds a card for the same city. Each ticked box becomes one
  entry of the request, so a card with both boxes sends two.
- Remote is a separate list, where the employer picks countries, groups such
  as the EU, or "Worldwide".
- No work model or area is ticked in advance.
- A draft cannot hold "remote" without an area, or "hybrid" without a city,
  so the form asks for them together.
- GOV.UK's guidance allows fields that appear after a tick if they stay
  simple, and warns that screen readers are not always told, so test it
  (https://design-system.service.gov.uk/components/checkboxes/, read on
  2026-12-14).

## Remote and hybrid in search (proposed)
- Search must index each city together with its work models. With two
  separate lists, a posting with office in Warsaw and hybrid in Wroclaw would
  wrongly match "office in Wroclaw".
- A posting with the remote area Poland and hybrid in Krakow matches both
  "remote in Poland" and "hybrid in Krakow".
- A candidate who filters "remote" sees only postings whose remote areas
  include their country. This is a hypothesis that candidates value it.
  We Work Remotely has a country filter, though its page does not say whether
  it means the candidate's country (`../research/market.md`).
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
| Employer name | `hiringOrganization` |
| Locations | one `jobLocation` entry per office or hybrid site, with `addressCountry` from the city's country code, which Google requires. No way to express hybrid work or office days was found, so only the page text carries them. |
| Remote | Any posting with a remote area carries `jobLocationType` `TELECOMMUTE`, with `applicantLocationRequirements` as a list of countries, groups expanded, and keeps its `jobLocation` entries when it also has cities. Google's examples allow both. Hybrid alone and office alone never carry it. The description must also say that the job can be 100% remote and where applicants may live. Worldwide has no documented form (open question 7). |
| Pay | `baseSalary`, one per posting, taken from the first contract option shown on the page. The conversion to `HOUR`, `DAY`, `WEEK`, `MONTH` or `YEAR` is open. A computed figure never goes into the markup, because Google asks for the employer's actual figure. |
| Contract type and work time | `employmentType`, several values allowed. Work time gives `FULL_TIME` or `PART_TIME`. The contract type adds its own value: B2B is `CONTRACTOR`, an internship is `INTERN`, and employment adds nothing. Mandate and specific-task contracts map to `CONTRACTOR`, not verified. |
| Description | `description`, as paragraphs |
| `published_at`, `expires_at` | `datePosted`, `validThrough` |

## Implementation notes (proposed)
- Money is held as `int64` minor units with two decimals, so no float rounding
  occurs and no library is needed. The API takes decimal strings, as the
  create request does today. Currencies with another number of decimals are
  not supported for now.
- A code from a table (contract type, city, area, skill) is looked
  up by the use case through an outbound port, because the domain does no I/O.
  An unknown code is the error `unknown_value`. For places, the use case passes
  the types of the codes to the domain, which does the check.
- In validation errors, a field inside a list is written like
  `contractOptions[0].pay.min`.
- The new columns are nullable, because a draft may be incomplete and the old
  app version must keep working during a rollout (`api/CLAUDE.md`).
- Apply is stored as two columns. No CHECK ties them together; the domain
  validates the pair (owner, 2026-12-16).

Storage of locations: one row per work option, in `job_posting_locations`.
Work models are not stored: they follow from the rows. The tables, the codes
and the rules that the database leaves to the domain are in `locations.md`.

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
- Working hours, such as core hours or a late start. An idea, to come back to
  (`../ideas/working-hours.md`, backlog entry 50).
- Exclusions and time zone limits in remote areas, and remote areas that
  differ by contract type.

## Open questions
1. Closed on 2026-12-17: the pay limits are hard ones only. A ratio between
   the maximum and the minimum, such as 3 times, waits for real postings.
2. Closed on 2026-12-17: the maximum is required, so a minimum-only salary
   never arises. Equal values give Google's single `value`.
3. Closed on 2026-12-17: the law allows an amount or a range
   (`../research/pay-transparency.md`). An open-ended "from X" is not a pay.
4. The format of the description and how an employer edits it.
5. Whether extra locations are priced, as an add-on (backlog entry 36 and
   epic question 18), and whether a second office in the same city counts as
   an extra location.
6. The default language for label fallback, and who reviews the labels.
7. Whether Google accepts a country group such as the EU expanded to
   countries, and how a worldwide posting can be expressed. With no city it
   has neither a job location nor a country, and we know of no valid markup
   for it. Worldwide is the group of all countries, so expanding it is
   possible, but the guidance for it was not found on Google's page.
8. Whether a new contract type needs code for its pay basis handling, and the
   conversion of pay to Google's units.
9. The skills list: who curates it, and how an employer suggests a missing
   skill.
10. Which GeoNames city file and which countries to load first, and where the
    credit to GeoNames appears. Tracked in backlog entry 51.
11. How a range of office days is normalized for search.
12. Whether a region may be a remote area. Google's examples use a state, and
    nothing was found for a Polish voivodeship.
13. Whether employers use office access, and whether it stays
    (`locations.md`, "Office access (trial)").

## Related
Backlog entries 1, 26, 42, 45, 47 and 50, `../research/seo.md`,
`../research/market.md`, `job-posting-storage.md`, `job-posting-api.md`,
`search-service-contract.md`, `locations.md`,
`../ideas/pay-calculator.md`,
`../ideas/posting-language-and-translations.md`,
`../ideas/working-hours.md`.
