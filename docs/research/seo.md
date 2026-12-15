# SEO and Google for Jobs

- Scope: global
- Last checked: 2026-12-15

How job pages reach candidates through Google, and what that means for our
data and for the URLs of search and filter pages. Confidence labels are
explained in `market.md`.

## What Google requires
Source: Google's job posting guide, read in full on 2026-12-11 (the page says
it was last updated on 2026-09-08). The reading of 2026-12-09 had only a
summary of its last quarter.
https://developers.google.com/search/docs/appearance/structured-data/job-posting

- Required properties: `datePosted`, `description`, `hiringOrganization`,
  `jobLocation` and `title`. `jobLocation` is not required when
  `applicantLocationRequirements` is present.
- `description`: the full job in HTML, including duties, qualifications,
  skills and working hours. It must differ from the title. Only `<p>`, `<ul>`
  and `<li>` are recognized, and paragraph breaks (`<br>`, `<p>` or `\n`) are
  the minimum.
- `hiringOrganization`: the company name, not the place that hires. The value
  `confidential` is allowed for an anonymous employer.
- `jobLocation`: a physical place, with `addressCountry` required. A job with
  several locations lists several `jobLocation` entries in one array, and
  Google picks the best one to show for the query.
- `title`: the job title only. No job codes, addresses, dates, salaries or
  company names. Do not overuse special characters.
- Recommended properties: `applicantLocationRequirements`, `baseSalary`,
  `directApply`, `employmentType`, `identifier`, `jobLocationType` and
  `validThrough`. Beta: education and experience requirements.
- `baseSalary`: only an employer may provide it. The unit is one of `HOUR`,
  `DAY`, `WEEK`, `MONTH` or `YEAR`, in capitals. A range uses `minValue` and
  `maxValue`. The page does not say whether one of them alone is accepted.
- `employmentType`: `FULL_TIME`, `PART_TIME`, `CONTRACTOR`, `TEMPORARY`,
  `INTERN`, `VOLUNTEER`, `PER_DIEM` or `OTHER`. Several values may be given.
- `jobLocationType` with the value `TELECOMMUTE` is only for jobs that are
  100% remote, and is required for them. Occasional or negotiable remote work
  must not carry it. A remote job needs at least one country of eligible
  applicants, in `applicantLocationRequirements`, or Google uses the country
  of `jobLocation`. The description must clearly state that the job is 100%
  remote and where applicants may live. The page documents no worldwide
  option.
- Google's own examples (read 2026-12-11): a job that can be done at an
  office in Detroit or at home in the US carries `jobLocation` and
  `TELECOMMUTE`. A job at an office or at home in Michigan or Texas carries
  `jobLocation`, `TELECOMMUTE` and `applicantLocationRequirements` as a list
  of two states. So remote together with an office is allowed, and several
  applicant areas are allowed. At least one country is required.
- Rechecked on 2026-12-14, with part of the page read only as a summary: no
  way to express hybrid work or office days was found, and no country group
  such as the EU is mentioned.
- Rechecked on 2026-12-15 for the location properties, with the first 39,907
  of 54,720 characters read verbatim and the rest only as a summary:
  `addressCountry` is the one property that `jobLocation` must have, and the
  page says to include as many other address properties as possible. Its
  examples of `applicantLocationRequirements` use a country and a state. The
  part that was read has nothing on a worldwide or EU-wide job, or on hybrid
  work.
- Everything in the markup must be visible on the job page. Google's example
  of a violation is a salary in the markup that the page does not show.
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
  Not allowed: descriptions that need a login, jobs without a way to apply,
  applicants paying, fake jobs, jobs whose purpose is to collect data,
  incomplete descriptions, false location data, ads disguised as jobs, and
  candidates offering services.
- The page does not say whether aggregators are allowed.

## Where Google shows jobs
- The same guide lists the regions where Google's job search experience is
  available. Its Europe list is Austria, Belarus, Belgium, Denmark, France,
  Germany, Greece, Italy, the Netherlands, Portugal, Russia, Spain,
  Switzerland and the United Kingdom. Poland is not on it. The page gives no
  reason.
- Observed once on 2026-12-11: a Polish search for a Java developer job in
  Warsaw on google.pl, from a machine that Google placed in Warsaw, after
  rejecting cookies. It showed ads, ordinary results (a pracuj.pl search page
  and a No Fluff Jobs list page), an AI overview and no job listings panel.
  Its tabs included one for job comparison sites (the label was in Polish),
  which listed aggregators such as Adzuna and Jobted as ordinary results. One
  query in one session, not a systematic test. The absence of a panel was
  judged from the page text and its links, not from a screenshot.
- Our reading, not verified: in Poland the job markup has little visible
  payoff, and visibility comes mainly from ordinary indexing of fast,
  crawlable job pages and landing pages. The markup is still worth adding:
  the Indexing API works only for pages that carry it, all six competitors
  checked publish it, and the region list can change.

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

Observed on 2026-12-11:
- justjoin.it gives every location of an offer its own page. For one offer
  with five locations, three pages were fetched. Each answered with its own
  URL, named itself as canonical, was `index, follow`, had the same title and
  listed only its own city in the markup. The listing API gives each location
  its own slug. Whether this ranks better than one page with several
  locations is not verified.
- Bulldogjob, for an offer shown as "From 27 200 PLN", wrote `minValue`
  27200 and `maxValue` null. Its unit was the lowercase `month`, and its
  address had the misspelled key `streetAdress`. That shows what it sends,
  not what Google accepts.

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
  an employment type, a posted date and an expiry date. Missing expiry
  should be allowed but visible, since Google treats it as optional. Pay is
  mandatory by our own rule (`design/job-posting-fields.md`), although Google
  treats it as optional.
- Expiry must remove the job: the page answers 404 or 410, or the markup
  goes, and the sitemap drops it. Expired pages left alive risk a manual
  action.
- A job page needs a stable, readable public URL. The public ID (0005) is
  the likely base.
- One URL per posting, whatever its number of locations: Google's guide
  describes several locations in one page. City queries are served by the
  place landing pages below. This is proposed in
  `design/job-posting-fields.md`.
- The markup is generated from our own fields and is not shown on the page.
  What it states must still be visible on the page, so it translates our
  labels (for example B2B to `CONTRACTOR`) and never adds facts.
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
- Any ranking effect of `directApply`.
- Whether Google accepts a salary with only `minValue` or only `maxValue`.
  The Rich Results Test needs a public page, so it waits for one.
- Why Poland is not on Google's region list, and whether Polish users ever
  see a job panel. Also whether the markup affects ordinary ranking, and
  whether a job board can appear on the comparison-sites tab.
- Whether a page per location ranks better than one page with several
  locations.
- Whether the Indexing API quota can be raised, and how.
- Whether Google accepts aggregator pages.
- Which competitor pages appear in Google's job experience in the regions
  where it exists, and how traffic splits between Google and direct visits.
- Page speed, mobile layout and rendering of any competitor.
