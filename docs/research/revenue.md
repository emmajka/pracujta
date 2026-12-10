# Revenue options

- Scope: global
- Last checked: 2026-12-10

How job boards earn, which Polish and EU rules limit each option, and what
that means for us. Confidence labels are explained in `market.md`. Nothing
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

## What this means for our design
Analysis, not a decision.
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
