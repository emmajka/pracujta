# Search research

- Scope: global
- Last checked: 2026-12-10

How competitors search and filter, which engines could power our search, and
what speed and caching rules apply. Nothing here is built or decided.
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

Not covered: No Fluff Jobs (HTTP 403 again), Indeed's help page (Cloudflare
check), the theprotocol.it text box, and the Bulldogjob and solid.jobs text
boxes. A secondary article lists salary, contract, location, remote and
experience filters for No Fluff Jobs, nothing on operators.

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
