# Revenue options

- Scope: global
- Last checked: 2026-12-20

How job boards earn, which Polish and EU rules limit each option, and what
that means for us. Confidence labels are explained in `README.md`. Nothing
here is legal or tax advice, and nothing is decided.

## What incumbents report
Grupa Pracuj, FY2025 results release of 2 April 2026. Verified, read in full:
https://ir.grupapracuj.pl/en/news/452672-grupa-pracuj-sums-up-fy-2025-strengthening-position-and-growing-results-on-a-demanding-market
- Group revenue PLN 811.2m. Poland PLN 570.9m, most of it from pracuj.pl
  (no figure).
- Pracuj.pl: 500.8 thousand recruitment projects (+1.4%), average price of a
  project +1.7%, 61,800 employers actively using it.
- HR software is 27% of group revenue. eRecruiter has 2,332 customers and a
  monthly recurring revenue of PLN 4.35m. softgarden (Germany) has PLN 8.03m.
- Robota.ua (Ukraine) gives one free posting a month. 556 thousand of more
  than 1.4 million projects were paid.
- The release does not mention candidate-paid products, CV database access,
  advertising or paid market data. That is not proof that none exist.
- The results presentation could not be read. A search snippet gave Germany
  at PLN 150.2m, the release gives PLN 176.5m for DACH with softgarden. We
  use the release.

Our arithmetic, not source figures:
- Poland revenue per project is at most about PLN 1,140. It is a ceiling,
  because Polish revenue has other lines and a project may hold several
  items.
- eRecruiter averages about PLN 1,865 per customer a month.
- About 40% of Robota.ua projects were paid.

Others:
- Indeed sells pay per click and pay per post, takes placement fees, and
  names "Premium Sponsored Jobs" as a growth driver. Secondary, from search
  summaries of https://recruit-holdings.com/en/ir/business-overview
- Vendor advice lists postings, subscriptions, CV access, featured listings,
  pay per click and sponsorship, and says boards combine two or three. One
  survey it cites puts duration-based postings as the main income of 53% of
  boards. Vendor, not independent.
  https://niceboard.co/learn/monetizing/4-different-revenue-models-for-job-boards
- Polish boards, from `market.md`, `payments.md` and `marketing.md`: tiers
  with extra locations and boosts, packs, volume discounts, an employer
  profile included in the paid ad, "unlimited access" by contact form, a
  sponsor on a salary report, and a paid market-data product at
  theprotocol.it (seen, price not found). Aplikuj sells an employer profile
  package separately (secondary): https://www.aplikuj.pl/cennik

## Options
| Option | Evidence | Limits in Poland and the EU | Fit |
|--------|----------|-----------------------------|-----|
| Paid postings, packs | Core of incumbents | Invoices, KSeF (entry 21) | Core, shaped |
| Visibility add-ons | justjoin tiers: boosts, locations | None found | First step after postings |
| Employer profile, branding | Included at justjoin, sold at Aplikuj | None found | Free first, paid later |
| Subscription, "unlimited" | Rocket Jobs, form only | Postpaid carries credit risk | After paying employers |
| Pay per click or application | Jooble terms, Indeed | Needs traffic, click disputes | With traffic only |
| Market data, sponsored reports | justjoin report sponsor, theprotocol.it | Pay transparency may raise demand (our inference) | After enough data |
| Display ads, newsletter sponsors | Vendor lists | Cookie consent, not researched | Needs traffic |
| ATS software | 27% of Grupa Pracuj | CV storage, GDPR | Large, not now |
| CV database, sourcing | Common globally (vendor) | Separate consent, `ideas/candidate-profiles.md` | Park |
| Fees from candidates, recruiting services | None in the release | Agency rules unresolved | Reject |

## Poland and the EU
Secondary unless marked, from search summaries.
- Pay transparency: art. 18 §3ca of the Labour Code applies from 24 December
  2025. The employer gives the pay in the ad or, if the ad has none, before
  the interview. Pay in the ad may therefore be a product choice, not a
  legal duty. Sources disagree on the article number, and none ties the rule
  to boards.
  https://zielonalinia.gov.pl/nowelizacja-kodeksu-pracy-jawnosc-wynagrodzen-i-rownosc-szans/
- The full EU directive: transposition deadline 7 June 2026. A government
  draft of 29 April 2026 is pending, with no final date found. EY reports
  fines of PLN 2,000 to 60,000.
  https://www.ey.com/pl_pl/insights/law/przejrzystosc-i-rownosc-wynagrodzen-nowe-obowiazki-pracodawcow-w-polsce
- Employment agencies: the labour market act of 20 March 2025 (Dz.U. 2025
  poz. 620) requires agencies to be registered. We found no source on
  whether a board that only publishes ads is an agency, or on a ban on fees
  from candidates. https://eli.gov.pl/eli/DU/2025/620
- DSA Article 19 exempts micro and small online platforms from the platform
  duties of Section 3, which should cover ad transparency. Hosting duties
  such as notice and action still apply. Verify against the text.
  https://www.springlex.eu/en/packages/dsa/dsa-regulation/article-19/
- CVs: sources say use for future recruitments needs a separate consent. A
  court ruling cited by a vendor was not checked.
  https://kadry.infor.pl/wiadomosci/7692108,czy-pracodawca-moze-przechowywac-cv-kandydata-na-potrzeby-kolejnych-rekrutacji.html
- Other EU markets: each needs local registers, payment methods and VAT
  rules. Not researched.

## Subscriptions and allowances
Read on 2026-12-20. It extends the first note in
`../ideas/subscriptions-and-postpaid-billing.md`.
- Aplikuj.pl (verified, its own price list valid from 2026-01-01):
  single ads with quantity discounts of 10% for 3 ads, 15% for 5 and 20% for
  10, and a quote above that. It also sells "Abonament", a yearly budget for
  publishing and promotion, and "NoLimit", unlimited ads with an employer
  profile and a social media package, billed quarterly or yearly. No
  subscription price is shown. Each ad and subscription is valid for 12
  months from purchase. The page names a free built-in ATS, not tied to a
  tier. https://www.aplikuj.pl/dla-pracodawcow (the old `/cennik` redirects
  there).
- Infopraca.pl (verified): single ads only, 310 zl net for 21 days and 410 zl
  net for 60 days, and packages on request. The page shows two figures per
  ad, and we read the lower one as current (unverified).
  https://www.infopraca.pl/en/company
- JOIN, an ATS vendor (verified, prices without VAT): Standard EUR 17 per
  active job a month billed annually (EUR 20 monthly, from the page's meta
  description only), Advanced EUR 34 billed annually, and Enterprise by quote
  from 15 roles. Standard and Advanced allow up to 15 active jobs. The unit
  is a slot for one active job, not a count of postings: archiving a job
  frees its slot, and slots are billed whether used or not. Adding slots is
  charged pro rata at once, removing them waits for the end of the period.
  Cancelling needs notice of 5 days (monthly) or 30 days (yearly). The
  pipeline, messaging and scorecards come in every tier, and Advanced adds
  the API, export and integrations. Its "2 months free" for annual billing
  does not match its own prices, which differ by 15%.
  https://join.com/en/pricing and
  https://help.join.com/account-settings-and-billing/subscription-plans
- Jobboardly (vendor of job board software): subscriptions suit agencies,
  large employers and monthly posters, and a buyer should check what happens
  to unused posts. Its own plans reset credits each period, with no carry
  over. It lists a 15-pack of ads at about USD 305 an ad and packs of 3 to
  15 at 10% to 30% off.
  https://www.jobboardly.com/blog/5-job-board-pricing-models-compared
- Cavuno (vendor of job board software, no method given for its ranges):
  subscriptions suit repeat hirers and poorly suit employers that hire once
  or twice a year, and annual plans are 15% to 20% below monthly. Its
  lifetime value of about USD 6,000 assumes a 5% monthly churn that it does
  not source. https://cavuno.com/blog/job-board-pricing-models

Our arithmetic, from the owner's example (2026-12-20), not a source figure:
10 postings of 30 days for USD 1,000 is 300 posting-days at USD 3.33 each. A
subscription of USD 800 for 15 postings of 7, 14, 21 and 28 days, spread
evenly, averages 17.5 days: 262.5 posting-days at USD 3.05, about 9% less.
If every posting runs 28 days it is 420 posting-days at USD 1.90, 43% less.
The duration mix decides what the employer gets.

## What this means for our design
Analysis, not a decision.
- A subscription fits the credit ledger as a monthly grant of credits with an
  expiry (`../epics/job-posting-lifecycle.md`). Submit, review and publish
  stay the same. Proposed: build it after the first paying employers (backlog
  entry 37).
- Proposed: count an allowance in posting-days, or cap the duration of each
  allowance posting, so that a bare count does not invite every posting to
  take the longest duration. JOIN's slots of concurrent active jobs are
  another unit.
- A subscriber discount means the price lookup takes an optional plan
  modifier. The order stores the price paid, so history stays right.
- No source ties chat to a plan. JOIN includes an ATS in every tier and
  Aplikuj offers one free. We have no source on what employers pay extra for.
- Postings first. Ads, click billing and sponsors need traffic, and reports
  need data, which we do not have.
- The catalog is duration times quantity. Competitors also sell tiers with
  locations and boosts. Proposed: a credit stays one posting, and add-ons are
  separate catalog items with a `kind`. Open, backlog entry 36.
- Price sanity, our arithmetic: each PLN 10,000 a month needs about 67
  postings a month at PLN 150. The justjoin one-day snapshot shows 20,859
  live offers, so PLN 100,000 a month would be roughly 3% of that, if every
  posting is paid.
- One income source is a concentration risk. Grupa Pracuj reduced it with
  software, partly bought. For a board without traffic, other lines are
  premature.
- Fees from candidates and recruiting services contradict the vision and
  have an unresolved legal status. Proposed: reject.

## Not verified
- Pracuj.pl revenue by product, from the presentation that did not open.
- Any Polish board's price for CV access, and theprotocol.it's data product.
- Whether a board that publishes ads is an employment agency, and any ban on
  fees from candidates.
- Cookie and ePrivacy rules for ads, VAT on cross-border employers, affiliate
  and event income.
- The Polish transposition date and final text of the pay directive.
- The justjoin.it employer prices: its pricing page redirected to
  rocketjobs.com, which was not followed. Current Pracuj.pl prices: only an
  undated third-party blog turned up (unverified).
- Aplikuj's price per ad and per subscription, and JOIN's monthly price of
  the Advanced tier.
- Churn and renewal rates of subscriptions in our market.
- Whether Polish payment providers support recurring charges, and how a
  recurring invoice and KSeF work (backlog entry 21).
