# SEO and Google for Jobs

- Scope: global
- Last checked: 2026-12-10

How job pages reach candidates through Google, and what that means for our
data and for the URLs of search and filter pages. Confidence labels are
explained in `market.md`.

## What Google requires
Source: Google's job posting guide, read on 2026-12-09. About a quarter of
the page, near its end, was available only as a summary, so statements from
that part are marked.
https://developers.google.com/search/docs/appearance/structured-data/job-posting

- Required properties: `datePosted`, `description`, `hiringOrganization`,
  `jobLocation` and `title`. `jobLocation` is not required when
  `applicantLocationRequirements` is present. Remote-only jobs use
  `jobLocationType`. The description must be complete HTML and must differ
  from the title.
- Recommended properties: `applicantLocationRequirements`, `baseSalary`,
  `directApply`, `employmentType`, `identifier`, `jobLocationType` and
  `validThrough`. Beta: education and experience requirements.
- `validThrough` is required for a job that has an expiry date. Leave it out
  when the job never expires or the date is unknown.
- Expired jobs are not allowed. Remove a filled job. A job can be removed by
  returning 404 or 410, by a `validThrough` in the past, or by removing the
  markup. Ignoring expired jobs may lead to a manual action.
- The Indexing API is recommended for job URLs because it prompts a faster
  crawl, and it can ask for a removal. Sitemaps are still advised.
- Indexing API details, read on 2026-12-10 from its pages (the quota page
  lists the limits): it works only for pages with `JobPosting` markup (or
  broadcast events). It can update a URL, remove one, read the status, and
  send batches of up to 100. A removal needs the URL to answer 404 or 410, or
  carry `noindex`, first. The default quota is 200 publish requests a day
  per project, for updates and removals together, plus 380 requests a minute
  in total. A batch counts per URL. Use is free.
  https://developers.google.com/search/apis/indexing-api/v3/quota-pricing
- Do not change `datePosted` when the posting has not changed, and keep it
  genuine. Wrong or misleading job details in a posting or its markup are not
  allowed. https://developers.google.com/search/blog/2021/07/job-posting-updates
- `directApply` means the user can apply on the job's own page or follow the
  employer's own instructions. Google says it is still developing its use,
  so there may be no visible effect.
- Policies: markup only on a page for a single job, never on list or search
  pages. The markup must be on the same page as the readable description.
  Not allowed: descriptions that need a login, applicants paying, fake jobs,
  jobs whose purpose is to collect data, incomplete descriptions, ads
  disguised as jobs, and candidates offering services.
- The page does not say whether aggregators are allowed.

## What competitors publish
Read from the HTML of one to a few offer pages per site on 2026-12-09. A
sample, not a guarantee.

| Site | Markup seen |
|------|-------------|
| justjoin.it | Most complete: pay range with unit, expiry, organization with logo, full address, remote flag, employment type |
| solid.jobs | Pay, expiry, experience, a site identifier, `directApply` false |
| pracuj.pl | Pay (empty when undisclosed), expiry, address with coordinates, experience |
| theprotocol.it | Pay without a unit, expiry, organization as plain text |
| Bulldogjob | Expiry, organization with id, experience, remote flag, no pay on the one checked |
| OLX Praca | Minimal: title, location, organization, date, employment type |

All six use `JobPosting` markup, so it is the standard, not a differentiator.

## Site structure seen at justjoin.it
Its `robots.txt` lists seven sitemaps: active jobs, categories, core pages,
locations, locations with categories, top locations and top companies.
That is a landing page for each combination of place and category. Company
pages live under `/brands/story/<company>`. Offer URLs carry a readable slug
of company, title and city.

## Search and filter URLs at competitors
Measured on 2026-12-10, signed out. We read `robots.txt`, the canonical link
and the robots meta tag, and fetched pages for their status.
- justjoin.it landing pages are paths, `/job-offers/<place>/<category>`. One
  checked, `/job-offers/warszawa/java`, has its own title and heading
  ("Jobs Java Warszawa - 515 job offers"), points to itself as canonical
  and is `index, follow`. One sitemap file of place and category pages holds
  1,574 URLs, none with a query string, and lists that page.
- justjoin.it filter state is in the query string: `?skills=Java`,
  `?keyword=java+scala`, `&sortBy=newest`. These pages are `index, follow`
  but their canonical is `/job-offers/all-locations` and the title is
  generic. `robots.txt` does not block them.
- justjoin.it answers 404 with `noindex` for `/job-offers/atlantis/cobol` and
  `/job-offers/warszawa/cobol`, so unknown or empty combinations are not
  pages.
- pracuj.pl puts keywords in a path, `/praca/java;kw`, and categories as
  `;cc,5016`. The keyword pages we checked are `index,follow` with
  themselves as canonical and answer 200, including a nonsense word
  (`/praca/xqzvwk;kw`) and `java or python`. So its keyword pages are an open
  set.
- theprotocol.it uses a path for a Java filter, `/filtry/java;t`. OLX Praca
  uses `/praca/q-java/`, self-canonical and `index, follow`.
- Google's faceted navigation guide: filters in a path need a fixed order
  and no duplicates, and a combination with no results should answer 404.
  A canonical on filter URLs may reduce crawling over time but is described
  as less effective than `robots.txt` or URL fragments. Google generally does
  not crawl or index fragments. Verified:
  https://developers.google.com/crawling/docs/faceted-navigation
- Google's URL guide: use readable words, `key=value` parameters joined by
  `&`, hyphens between words, and the History API when JavaScript changes
  content. Words in a URL "may help" Google understand the page. Its
  ecommerce guide allows path segments or query parameters for variants and
  says to use the URL without the optional parameter as canonical. Verified:
  https://developers.google.com/search/docs/crawling-indexing/url-structure
  https://developers.google.com/search/docs/specialty/ecommerce/designing-a-url-structure-for-ecommerce-sites

## What this means for our design
This is analysis, to be decided in design, not a decision.
- A job needs a hiring organization as its own entity, one or more
  locations plus a remote flag, pay as minimum, maximum, currency and unit,
  an employment type, a posted date and an expiry date. Missing expiry and
  pay should be allowed but visible, since Google treats them as optional.
- Expiry must remove the job: the page answers 404 or 410, or the markup
  goes, and the sitemap drops it. Expired pages left alive risk a manual
  action.
- A job page needs a stable, readable public URL. The public ID (0005) is
  the likely base.
- Place and category landing pages should be planned early. They are how
  competitors capture searches.
- `marketing.md` already lists landing pages by place and category as the
  standard pattern. Beyond that: a landing page is a concrete URL that
  answers with its own title, heading and jobs, names itself as canonical
  and is in the sitemap. A route pattern such as `/{place}/{skill}` is only
  how the server matches it. The route must check the values against known
  lists and answer 404 for anything else, as justjoin.it does and as Google
  advises. Whether a small combination becomes a page needs a minimum number
  of postings. The number is open, backlog entry 39.
- Whether the shape is a path or a query string is not what makes a page
  rank, as far as the sources say. What counts is a distinct, indexable
  page. Paths keep the set of pages closed, and query strings are open
  ended.
- State such as keyword, sort and several chosen skills stays in the query
  string, with a canonical that points to the nearest landing page. A
  single function that sorts and cleans parameters can build the canonical
  URL and the cache key (`search.md`).

## Not verified
- Whether Google indexes competitors' query-string pages, and which of their
  landing pages rank for queries such as "java wroclaw". A web search did not
  show a justjoin.it page for that query, and the tool is US-oriented.
- How blocking a URL in `robots.txt` interacts with a canonical tag on it.
- The tail of Google's guide, and any ranking effect of `directApply`.
- Whether the Indexing API quota can be raised, and how.
- Whether Google accepts aggregator pages.
- Which competitor pages actually appear in Google for Jobs, and how
  traffic splits between Google and direct visits.
- Page speed, mobile layout and rendering of any competitor.
