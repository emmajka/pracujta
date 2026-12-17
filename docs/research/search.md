# Search research

- Scope: global
- Last checked: 2026-12-17

How competitors search and filter, which engines could power our search,
what interface standards and features from other sites exist, and what speed
and caching rules apply. Nothing here is built or decided.
Confidence labels are explained in `README.md`. "Measured" means our own
queries on the live site, signed out, on 2026-12-10, and counts are one-day
snapshots. A measured claim is verified for that day only.

## How competitors search
Method: the same queries on each site, comparing result counts. Numbers are
offers found.

| | Text box | Filters seen |
|--|----------|--------------|
| justjoin.it | words only, no operators | category tiles; sidebar of salary-only, date, work mode, contract, work type, experience, language, tools, professional skills, soft skills, requirements. Every option shows a count. |
| rocketjobs.pl | same behavior as justjoin.it | not checked |
| pracuj.pl | words only, no operators | keyword, category, location with radius. Sidebar: level, contract, work time, work mode, publication time, extras. Salary is a checkbox "only with ranges". No technology filter seen. |
| LinkedIn | boolean documented, see below | signed out, the filter buttons we could read were "Date posted" and "Company" |
| Bulldogjob | not tested | location with radius, position, technology, level, contract, salary range with "only with ranges" |
| solid.jobs | no text box seen on the IT list | level, role, specialization, contract, mode, location, salary slider |

Findings, all measured unless marked:
- justjoin.it, rocketjobs.pl and pracuj.pl have no boolean search. On
  justjoin.it `react` gave 1,185, `vue` 90, `react vue` 61, `react OR vue`
  34 and `react NOT vue` 26, and 16 of those 26 still carry the Vue.js tag.
  On pracuj.pl `java` gave 752, `python` 1,681, `java python` 199, `java or
  python` 84 and `java not python` 10. The counts fit `or` and `not` being
  searched as ordinary words with every word required (an inference from the
  counts). Quotes changed nothing on pracuj.pl (2,175 either way) and
  `-python` gave the same 199 as `java python`. rocketjobs.pl behaves like
  justjoin.it: `sprzedawca OR kasjer` returned 0 offers, while each word
  alone returned hundreds. The other boards in the table were not tested.
- justjoin.it's box suggests skills and positions with counts, but picking a
  suggestion only writes its text into the box. No chip is created and
  picking a second skill replaces the first. A submitted skill becomes
  `?skills=Scala`. `?skills=Java&skills=Scala` returned only the Java count
  (2,520) and `?skills=Java,Scala` returned zero.
- The sidebar "Tools & technologies" does OR: Python (5,626) plus SQL
  (4,418) gave 7,982. Expanded on the unfiltered page it listed 15 entries,
  not including Scala, Rust or Go. We found no search field inside it.
  The URL carries `technologies=python-<hash>,sql-<hash>`.
- Counts differ by path on justjoin.it: the `skills=Java` filter 2,520, the
  sidebar Java option 2,683, the Java category page 1,551.
- Polish word forms: pracuj.pl gave 1,356 for both `programista` and
  `programisty`. justjoin.it gave 254 and 335. rocketjobs.pl gave 210 for
  `kasjer`, 222 for `kasjera` and 158 for `kasje`. The counts differ between
  forms at the two Just Join IT boards and not at pracuj.pl. Why is unknown.
  Pracuj.pl may match word forms, which is an inference.
- LinkedIn's help page documents `AND`, `OR`, `NOT` in capitals, quotes and
  parentheses, with the order quotes, parentheses, NOT, AND, OR. It says
  wildcards and braces are unsupported. It describes the main search bar, and
  we could not confirm that the Jobs search obeys it. Signed out,
  `java OR python` showed "7,000+" against "6,000+" for `java`, which fits OR
  but the counts are coarse buckets. Verified from the page:
  https://www.linkedin.com/help/linkedin/answer/a524335/
- Indeed's employer-side guides describe `AND`, `OR`, `NOT`, quotes and
  parentheses for CV search. That is a different product, so it says nothing
  about job search. Secondary, from search summaries.

Not covered: Indeed's help page (Cloudflare check), and the Bulldogjob and
solid.jobs text boxes. No Fluff Jobs gave HTTP 403 again on 2026-12-17, so
what we know of it is below, from the owner. A secondary article lists
salary, contract, location, remote and experience filters for No Fluff Jobs,
nothing on operators.

### Search boxes of the Polish IT boards, added 2026-12-17
- theprotocol.it, measured 2026-12-17, signed out, from the element tree of
  its home page: four separate typed boxes. Translated, they are
  "Specializations / Technologies", "Work mode / Location", "Pay / Contract"
  and "Experience level", with a clear and a search button. Under them are
  technology tiles with an offer count and a percentage change. We could not
  test typing, because the browser pane missed the input.
- justjoin.it home page, read 2026-12-17: the filter panel has salary with
  the basis "gross per month (UoP) or net plus VAT (B2B)", publication date,
  working mode, contract, work type, experience and language. The profile has
  "Saved" alerts and "Matched" recommendations.
- Owner's observations, 2026-12-17. Unverified, we did not repeat them:
  - justjoin.it: typing `java` suggests skills (Java, Javascript) and
    positions. Picking a position pastes its text, with no chip. Location is
    a separate box with a distance option, such as 30 km.
  - theprotocol.it: suggestions include keywords with versions, such as
    `java 8+`. A place typed into the box is offered as a location filter.
    Picking a chip applies it at once and goes to the results page, and each
    added chip searches again. It has more chips than justjoin.it.
  - Bulldogjob: three suggestion groups: location, position, technology.
  - rocketjobs.pl: a location box next to the text box. `Java` suggests
    `Javascript` with a count ("79 offers"). After one skill is picked it
    offers no more chips. It suggests non-IT roles too, such as electrician.
  - No Fluff Jobs: clicking the box shows four groups, and `java` gives
    technology, position and full-text groups. A place gives a location
    group. The owner sees no way to write AND, OR or NOT.
- Owner's screenshots of No Fluff Jobs, 2026-12-17. The owner says the
  site is No Fluff Jobs. We read the images and did not open the site:
  - The empty box shows recent searches as chips and four groups: category
    (backend, frontend, fullstack, mobile), technology, location (a city,
    remote, hybrid, field work) and pay (over 10k, 15k, 20k, 25k PLN, and a
    custom range). A legend lists the keys: Esc closes, arrows move, Enter
    searches, Tab adds a tag, Backspace removes one.
  - The placeholder says to search among 20,719 offers by position,
    technology, location or company. The page has a domain row (IT,
    marketing, customer service, sales, HR, engineering, other) and a
    filters button.
  - A card shows the contract type, the pay with its unit (per hour or per
    month), skill tags, the company and the location.

## Interface standards
Pages read on 2026-12-17. NN/g and Baymard sell research and training, and
Baymard's full articles are partly paid. Neither sells a job board.
- Suggestion lists, Baymard, 2022-08-02. At most about 10 suggestions on
  desktop and 4 to 8 on mobile. No scrollbar inside the list. Scope
  suggestions, such as a category, are styled differently from plain ones.
  Highlight the predicted part. The active item is clearly marked, Up and
  Down move through the list, and Return picks. Verified:
  https://baymard.com/blog/autocomplete-design
- Suggestions, NN/g, 2018-05-20. Do not suggest a query that returns zero or
  irrelevant results. Style typed text and suggested text differently. Show
  scope as a distinct part, indented under the suggestion. In their study
  users picked a suggestion in 23% of the cases where one was offered.
  Verified: https://www.nngroup.com/articles/site-search-suggestions/
- Search box, NN/g, 2001-05-12 (old). Make it a wide type-in field on every
  page. Keep advanced search off the home page and offer it from the results.
  Scoped search is risky: default to all, show the scope and give a one-click
  way to widen it. Verified:
  https://www.nngroup.com/articles/search-visible-and-simple/
- Filters, NN/g, 2014-03-16. Faceted navigation is several filters, one per
  dimension. It costs more to build and maintain than simple filters and
  needs metadata for every facet. Verified:
  https://www.nngroup.com/articles/filters-vs-facets/
- Mobile filters, NN/g, 2015-07-26. Show them in a tray over the results, not
  on a separate screen, and keep the total count visible. Users need to see
  the effect of a filter at once. Verified:
  https://www.nngroup.com/articles/mobile-faceted-search/
- Baymard's filtering hub (undated, 2026 copyright) reports that 51% of sites
  lack all five essential filter types (price, rating, color, size, brand),
  and 20% do not show the applied filters in an overview. It names a standard
  on combining values within one filter but gives no detail. Secondary, read
  from the hub's summaries: https://baymard.com/research/ecommerce-product-lists
- Accessibility, W3C APG. A combobox keeps focus in the input and points to
  the highlighted option with `aria-activedescendant`. Enter accepts and
  Escape closes. A multi-select listbox sets `aria-multiselectable`. The
  patterns have no chip input, so these two are the nearest. Verified:
  https://www.w3.org/WAI/ARIA/apg/patterns/combobox/ and
  https://www.w3.org/WAI/ARIA/apg/patterns/listbox/
- Algolia documents counts per facet value and AND or OR between facet
  filters. It does not say that a facet's counts ignore its own selection.
  Vendor: https://www.algolia.com/doc/guides/managing-results/refine-results/faceting/
- Google Cloud Talent Solution documents OR, AND and NOT operators, spelling
  correction, title autocomplete, histogram counts per facet and commute
  search by driving, transit, walking or cycling, up to one hour on
  historical traffic. Vendor:
  https://docs.cloud.google.com/talent-solution/job-search/docs
- LinkedIn lets a member keep at most 20 job alerts, daily or weekly. Verified,
  page "last updated 8 months ago":
  https://www.linkedin.com/help/linkedin/answer/a511279

## Features seen on other sites
Pages read on 2026-12-17, none dated. Help and feature pages are the vendors'
own words and show what a site offers, not that users want it. Vendor.
- Google Flights. A dates grid and a price graph for flexible dates. Tracking
  a route with any dates, with emails when the price changes significantly.
  "Best" and "Cheapest" tabs, where "Best" weighs price, convenience and ease.
  A beta badge for a price at least 20% below the typical median of 12
  months. https://support.google.com/travel/answer/7664728 and
  https://support.google.com/travel/answer/6235879 and
  https://support.google.com/travel/answer/16497283
- KAYAK. Flexible dates of plus or minus 3 days, a weekend or a month. Price
  alerts, typically on a 10% change. A price forecast for the next 7 days
  with a confidence level. A hotel map that opens by default with prices on
  it. A "freebies" filter. The filter list varies by destination and dates. A
  free-text "Smart Filters" box that applies the matching filters. About half
  of the search page was read verbatim and the rest from a summary, so the
  Explore map is secondary. https://www.kayak.com/c/help/search/ and
  https://www.kayak.com/c/help/pricing/
- Rightmove. Draw your own search area on a map (signed in), with distance
  as the fallback (a quarter mile up to 40 miles). Saved searches with alerts
  at a frequency set per search (instantly, daily, every 3 days, every 7
  days), at most 20. Keyword Sort: up to 3 keywords move matching listings
  up without removing the others. https://faq.rightmove.co.uk/support/home/
- Zoopla. A travel-time filter of 15 minutes to 1 hour 15, by driving,
  walking, train, public transport or cycling, combinable with the other
  filters. Alerts for new listings and price reductions.
  https://www.zoopla.co.uk/travel-time/
- Job boards. Posted-within filters at justjoin.it, Levels.fyi and Built In.
  "Salary only" at justjoin.it, and a salary-only list at rocketjobs.pl.
  solid.jobs says all its offers carry pay ranges, which is a site policy.
  Wellfound shows an equity range or "no equity" on the listing. Remote by
  region and country at RemoteOK, with no timezone filter seen. Language
  proficiency at justjoin.it. At Built In: company size, "early applicant",
  "easy apply" and at most 25 job alerts. Stage tags on Wellfound's company
  cards, not as filters. A benefits filter at RemoteOK with tags such as "no
  whiteboard interview" and "async". An identity check at rocketjobs.pl that
  tells recruiters a human applied.
- Not found on any page read, which is not proof that they do not exist:
  must-have against nice-to-have skills, hiding jobs already applied to,
  "new since your last visit", compare, exclude keywords, visa or relocation
  filters.

## Engines
Each fact has its source and label.
- PostgreSQL `websearch_to_tsquery` takes quoted phrases, the word `or` and
  `-` for negation, treats other punctuation as noise and never raises a
  syntax error. Verified, PostgreSQL 19 manual, section 12.3:
  https://www.postgresql.org/docs/19/textsearch-controls.html
- PostgreSQL 19 release notes list "Add full text stemmers for Polish and
  Esperanto". Verified:
  https://www.postgresql.org/docs/19/release-19.html
  A built-in `polish` configuration, and stems that are not dictionary words
  (`odkrywanie` becomes `odkrywan`), are shown in a blog post run on a
  development build. Secondary:
  https://www.depesz.com/2026/04/21/polish-configuration-for-tsearch/
  The same post says PostgreSQL 18 needs a hunspell dictionary. Our
  `docker-compose.yml` uses `postgres:19`. Not yet checked on that image.
- OpenSearch needs the `analysis-stempel` plugin for its Polish analyzer.
  Verified: https://docs.opensearch.org/latest/analyzers/language-analyzers/polish/
- Canonical's charm for OpenSearch has a production profile of at least 3
  cluster-manager and 3 data nodes, at least 8 GB each, with a JVM heap of 50%
  of RAM (4 to 31 GB), and a testing profile that runs one node. This is a
  vendor's packaging rule, not an OpenSearch requirement. Verified, vendor:
  https://canonical.com/data/opensearch/docs/latest/explanation/performance-profiles/
- ClickHouse's full-text index is generally available, and its own release
  says it does no scoring such as TF IDF or BM25 and stores no word positions.
  Verified, vendor:
  https://clickhouse.com/blog/full-text-search-ga-release
- Elasticsearch `simple_query_string` takes `+`, `|`, `-` and quotes.
  Secondary, from a search summary of the manual.
- Postgres limits as reported by others: its built-in ranking is weaker than
  BM25, a text index helps matching but not ordering by relevance, and
  filters run after the text match. Secondary and vendor (ParadeDB), read
  from search summaries only.
- Figma reports about 8 ms average search time on OpenSearch, for its own
  workload. Secondary, from a search summary of its blog post.
- Meilisearch and Typesense: no source found that confirms Polish stemming.
  Unverified.

## Speed and caching
- Response time limits: about 0.1 s feels instant, so only the result needs
  showing. About 1 s keeps the flow of thought, and no special feedback is
  normally needed between those two, though the user loses the feeling of
  working on the data directly. At about 10 s attention is lost, and
  feedback on the expected wait is needed. Verified, NN/g:
  https://www.nngroup.com/articles/response-times-3-important-limits/
- Cloudflare serves an expired asset and refreshes it in the background only
  when the origin sends `stale-while-revalidate`. Verified:
  https://developers.cloudflare.com/cache/concepts/revalidation/
  Support differs by CDN and the directive is optional in the RFC. Secondary.
- Go's `singleflight` collapses duplicate calls for one key into one. Verified:
  https://pkg.go.dev/golang.org/x/sync/singleflight
- Offset paging repeats or skips rows when data changes between pages, and
  keyset paging reduces it but needs a unique, unchanging sort key. Secondary:
  https://use-the-index-luke.com/no-offset
- Volume at competitors, measured: justjoin.it (IT) had 20,802 offers, with
  1,016 published since yesterday, 3,302 in the last week, 7,740 in two
  weeks and 12,258 in a month. Whether renewals count as new is unknown. The
  broad boards are larger: pracuj.pl 73,371 offers in all categories and
  rocketjobs.pl 48,145.

## What this means for our design
Analysis, to be decided in design, not a decision.
- Of the sites measured, none offers operators. The gap the owner feels as a
  frequent job seeker is choosing several skills at once: an OR within a
  searchable skills filter, with chips. Between different filters the rule
  stays AND.
- Skills should be normalized tags (`golang` and `go` are one tag) with
  their own filter, and the text box should cover title and description. Tags
  also avoid tokenizer trouble with `C++`, `C#` and `.NET`. Untested.
- Polish word forms may be a gap, since the Just Join IT boards return
  different counts per form. A posting has a language (decision 0002), so the
  text configuration follows it.
- Engine: start on PostgreSQL behind an outbound port, benchmark with seeded
  data, and move to OpenSearch if the benchmark or ranking needs say so. An
  IT launch is small: justjoin.it shows about 20,000 live offers, No Fluff
  Jobs reports more than 25 thousand active listings a month (company
  supplied, `market.md`), and the broad boards show 48,000 to 73,000. Open,
  backlog entry 38.
- Caching: a short lifetime with serve-stale, or a version stamp in the cache
  key. The `rev` column proposed in `design/job-posting-storage.md` is a
  candidate for the stamp. Precise invalidation per query is not advised
  because one posting touches many cached lists and counts. The detail page
  and the apply action read live data. Without transactions (decision 0008) a
  failed index update can leave search stale, so a periodic reconciliation is
  needed, tied to backlog entry 27. Open, backlog entry 40.
- Typing: a suggestions call per keystroke is cheap. Fetching full results per
  keystroke wastes work because a short prefix is rarely the final query. Fetch
  on intent, such as a highlighted suggestion. Debounce, cancel the older
  request and ignore a late answer. Idea:
  `ideas/search-box-query-parsing.md`.
- URLs: see `seo.md`. Landing pages are paths for combinations we choose.
  Keyword, sort and multi-value filters are query state. One normalizing
  function can serve the canonical URL and the cache key. Open, backlog
  entry 39.

### Proposals from the 2026-12-17 discussion
Analysis and the owner's views, to be decided in design. None is a decision.
- One text box for words and chips of a few kinds, and separate controls for
  the rest. Chips: skills first, later categories and companies. Location,
  pay, contract, level and work mode are filters in a panel, and the applied
  ones show as removable chips under the box. Picking a suggestion for a
  filter sets that filter. Reasons: facets cost more than simple filters
  (NN/g, 2014), users pick a suggestion in a minority of cases (NN/g, 2018)
  so the box must work as plain text, and theprotocol.it spreads the same
  inputs over four boxes. Our reading, not tested.
- Update the results in place when a chip is added. The owner dislikes the
  redirect on theprotocol.it, which is an unverified observation.
- Chips of one kind are OR by default, and results are sorted by how many
  chips match. In the built grammar a space is AND
  (`design/search-query-syntax.md`), so this is a rule for chips and not
  for words. Our reasoning. Open in `ideas/search-chips-as-typed-terms.md`.
- "Nice to have" chips that move matches up without removing the rest, as
  Rightmove's Keyword Sort does. The candidate marks them, so employers fill
  in nothing more. A skill level on the posting stays deferred
  (`design/job-posting-fields.md`).
- A skill is a plain code such as `java`, never a version such as `java 8+`.
  The owner doubts that employers will fill in versions. Versions stay in
  the text, which the text search finds.
- No radius search. The owner finds it rarely useful, since people look in
  their own city. Named areas, such as the Tri-City, stay, and a map shows
  the distance. No document describes the map yet. Its coordinates come from
  the places data.
- Titles are too varied to be chips: "Java developer", "Java engineer" and
  "Java backend developer" are one job (owner). A category chosen by the
  employer is the normalized role, and it fits non-IT roles such as a
  surgeon. A skill says what the person must know or do, a category what
  kind of job it is, and a domain which field. They would be separate tables:
  a category has one domain, a skill can have several, and a posting stores
  its categories so that the domain follows. A design topic, not written yet.
- A domain selector above the box, as the owner's No Fluff Jobs screenshot
  shows, scopes the suggestions and categories. The filter panel could follow
  the domain, as KAYAK's list follows the destination.
- Possible differentiators, none seen on the job boards we read: OR across
  skills with ranking by matches, nice-to-have chips, pay in context (a
  posting's pay against similar ones, as Google's deal badge does for fares,
  which needs enough data), filters that follow the domain, a map with pay on
  the pins, and sort tabs that explain "best". Alerts are expected, and the
  part we did not see is an alert that stores the chip query. No source we
  read measures which of these candidates use.

## Not verified
- Whether PostgreSQL 19's `polish` configuration exists on our image, and how
  well it stems IT job text that mixes Polish and English.
- Speed of filtered, faceted queries on PostgreSQL or OpenSearch at our
  volume. No benchmark was run.
- Whether Jobs search on LinkedIn obeys its boolean syntax, and any limit on
  operators by plan.
- Search behavior of No Fluff Jobs, Indeed and theprotocol.it.
- Typo tolerance and Polish stemming in Meilisearch and Typesense.
- Hosting cost, licenses and managed-service support for PostgreSQL 19 and
  OpenSearch.
- Whether competitors' filter facets are computed live or cached.
- How the theprotocol.it box behaves when typing, and every owner's
  observation above. No Fluff Jobs is known only from the owner.
- Whether a skills-first chip box with a filter panel beats separate boxes.
  No source we read tested job boards.
- Which of the proposed differentiators candidates would use.
- Unreadable on 2026-12-17: Zillow, Domain, eBay, Allegro, Glassdoor,
  ZipRecruiter, Bulldogjob and WeWorkRemotely (HTTP 403), the help pages of
  Skyscanner, Booking, Airbnb and Otodom (no articles), Indeed's help (404),
  and Material Design's chip page (did not render).
- Baymard on filter counts, apply buttons and AND or OR across filters. NN/g
  on apply buttons and on counts next to filter values.
- Whether Algolia's counts ignore a facet's own selection.
