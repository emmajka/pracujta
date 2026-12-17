# Localization and labels

- Scope: global
- Last checked: 2026-12-17

How the display text of coded values (work time, seniority, contract type)
is stored and shown in several languages, what the API and the URL carry, and
what the database should guard. It supports decision 0002 and is not a
decision. Confidence labels are explained in `README.md`. All pages below
were read on 2026-12-17.

## Three separate questions
- Integrity: how the database guards a stored code (a `CHECK`, a lookup
  table, or nothing).
- Display: where the text shown to the user lives (catalog files or tables).
- Transport: what crosses the API and the URL. Our reading, not verified:
  a code, so that responses stay language-neutral and cacheable.

## Plural forms differ by language
Source: CLDR 49, `plurals.json` (cardinal rules), read verbatim.
https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/plurals.json
- verified: English has two forms (`one`, `other`). Polish and Ukrainian have
  four (`one`, `few`, `many`, `other`).
- verified: Polish `few` is a count ending in 2 to 4 except 12 to 14, such as
  2, 22 and 104. Polish `many` covers 0, 5 to 19 and 100. Ukrainian `one`
  covers 1, 21 and 101.
- Our reading, not verified: a label like "+4 locations" needs a message with
  plural forms, not one string per language.

## Browser tools that need no table of our own
- verified: `Intl.DisplayNames` gives localized names of regions, languages,
  scripts and currencies from a code. Baseline "widely available" since
  April 2021.
  https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/DisplayNames
- verified: `Intl.PluralRules` returns the plural category of a number for a
  locale (`zero`, `one`, `two`, `few`, `many`, `other`).
  https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/PluralRules
- verified: `Intl.Collator` compares strings by the rules of a locale. The
  page gives German and Swedish as examples, not Polish.
  https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/Collator
- Not stated on these pages: Node.js support, and the `calendar` and
  `dateTimeField` types of `Intl.DisplayNames`.

## Message catalogs
- verified (the project's own docs): i18next keeps translations by language
  and namespace and stores plural forms as separate keys with CLDR suffixes
  such as `item_one` and `item_other`. It picks the form with
  `Intl.PluralRules`.
  https://www.i18next.com/translation-function/plurals
- verified (the project's own docs): FormatJS `intl-messageformat` uses ICU
  syntax, such as `{n, plural, =0 {...} one {...} other {...}}`. It works for
  CLDR languages that have plural rules.
  https://formatjs.github.io/docs/intl-messageformat/
- vendor: Weblate, an open-source tool with a hosted service, lists about 60
  file formats, among them gettext PO, JSON, i18next JSON and XLIFF. It
  clones, commits and pushes to a git repository.
  https://docs.weblate.org/en/latest/formats.html
  https://docs.weblate.org/en/latest/vcs.html
- verified: Go's standard library embeds files with `//go:embed` into a
  `string`, a `[]byte` or an `embed.FS`, so the backend needs no extra module
  to carry catalog files.
  https://pkg.go.dev/embed
- Unicode MessageFormat 2 is described as a Unicode standard and built into
  ICU4C and ICU4J. The page states no status and no CLDR release.
  https://messageformat.unicode.org/

## What the database can guard
Source: PostgreSQL 19 documentation, `current` pages.
- verified: adding a constraint scans the table to check existing rows. A
  `CHECK` or a foreign key added `NOT VALID` skips that scan, and
  `VALIDATE CONSTRAINT` then takes a `SHARE UPDATE EXCLUSIVE` lock. Adding a
  foreign key takes `SHARE ROW EXCLUSIVE` on both tables.
  https://www.postgresql.org/docs/current/sql-altertable.html
- Our reading, not verified: the page says most forms of `ADD` constraint
  take `ACCESS EXCLUSIVE`, and does not name `CHECK`.
- secondary: changing the list of a `CHECK` is a drop and an add of the
  constraint. This comes from a summary of the cut-off part of the page.
- verified: an enum value cannot be removed and the order cannot change
  without recreating the type. The page does not discuss translations.
  https://www.postgresql.org/docs/current/datatype-enum.html
- verified: a `CREATE DOMAIN` with a `CHECK` can be shared by several
  columns.
  https://www.postgresql.org/docs/current/sql-createdomain.html
- verified: Google's API guide says enums should gain values rarely, about
  once a year, and that a value set with a standard representation, such as
  language codes, should not be an enum. It targets protobuf APIs.
  https://google.aip.dev/126

## Language in URLs and requests
- verified: Google recommends a separate URL per language version:
  country domains, subdomains or subdirectories such as `example.com/de/`.
  URL parameters are marked not recommended. Google advises against
  redirecting by a guessed language, and against adapting content by IP.
  Its crawler usually does not send `Accept-Language`. Localized words in
  URLs are allowed.
  https://developers.google.com/search/docs/specialty/international/managing-multi-regional-sites
- verified: `hreflang` can be set in HTML, in an HTTP header or in a sitemap.
  Each version lists itself and all others, and pages that do not link back
  are ignored. `x-default` names a fallback.
  https://developers.google.com/search/docs/specialty/international/localized-versions
- verified: RFC 9110 says a server may ignore `Accept-Language`, a user agent
  cannot rely on it being honored, and a server that selects by it should
  send `Vary: Accept-Language`.
  https://www.rfc-editor.org/rfc/rfc9110.html#name-accept-language
- verified: BCP 47 tags are case-insensitive. A two-letter ISO 639-1 code is
  the preferred language subtag, and a script subtag should be left out when
  it adds nothing. Examples: `en`, `pl`, `uk`, `en-GB`.
  https://www.rfc-editor.org/rfc/rfc5646

## What competitors do
Our observation of https://justjoin.it on 2026-12-17, from page text:
- The page was in English. The filters Working mode, Contract type, Work
  type and Experience show English words.
- Paths use Polish-spelled city slugs, such as `/job-offers/warszawa` and
  `/job-offers/krakow`, and `/job-offers/remote`.
- No language switch or `/pl/` path was visible. The URLs behind the filter
  checkboxes were not exposed.

## What this means for our design
Proposals only.
- The API and the URL carry codes such as `full_time`, never labels or
  database IDs. The page language comes from the URL, such as `/pl/`.
- Labels of small fixed sets live in per-language catalog files keyed by
  code, with plural forms. The backend embeds its copy for emails and the
  Google markup. A test checks that every code has a label in every language.
- Places and skills keep names in tables, because they are large and curated.
- No `languages` table. The supported languages are a short list of tags in
  code, and a new one needs translated catalogs and a release anyway.
- A `CHECK` stays for structural code sets. Currency is a product list that
  will grow, so the domain holds it and the database keeps the code only.
  Open, see `../design/job-posting-fields.md`.
- The rendering approach decides where catalogs are read. Open, see the
  backlog.

## Not verified
- pracuj.pl and theprotocol.it returned 403 and nofluffjobs refused the
  fetch, so how competitors encode filters and switch language is unknown.
- Whether Googlebot indexes job pages that need JavaScript to show text.
- Which Go library renders ICU plurals for emails and the markup.
- The status of MessageFormat 2.
- How long adding a `CHECK` takes on our tables. Not measured.
- Node.js support of `Intl.DisplayNames`.
- That Weblate works with our file layout. Its git page does not list the
  file formats.
