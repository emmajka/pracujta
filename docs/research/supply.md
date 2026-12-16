# Supply research

- Scope: global
- Last checked: 2026-12-09

Where the first job postings can come from, and what is legally safe. This
is research, not legal advice. Confidence labels are explained in
`README.md`.

## Options
| Route | Status |
|-------|--------|
| Employers post directly | safe, the plan |
| Employer-authorized import | our idea, not researched |
| Applicant tracking system feeds | mostly closed to a multi-employer board |
| CBOP (public employment offices) | terms unverified |
| Scraping private boards | high legal risk |

### Employers post directly
Free first postings and the owner's contacts at outsourcing companies. This
matches what niche job board operators advise: seed supply yourself, sell to
people you know, offer a free pilot, then use traffic numbers as the pitch.
Secondary and vendor-sourced, so untested:
https://niceboard.co/learn/monetizing/get-employers-posting-jobs-on-job-board
Competitors already use a one PLN first ad (see `market.md`).

### Employer-authorized import
The employer gives us its careers page or a feed, and we keep the postings in
sync. It is our own suggestion. No competitor was seen doing it, and nothing
about the effort or the legal side was researched.

### Applicant tracking system feeds and aggregators
- Indeed's XML feed guide is written for applicant tracking system partners
  who publish for their clients. Its additional API terms, read from a
  summary, say to submit only jobs for which your software is the source of
  truth. A job board that hosts other employers' jobs therefore appears not
  to qualify. This is an inference. The pages state no fees.
  https://docs.indeed.com/job-sync-xml/xml-feed
- Jooble's terms mention posting free or through an XML channel but do not
  describe either. They ban automated scraping of Jooble content.
  https://pl.jooble.org/info/terms
- Google for Jobs is open to any site with valid job markup. See `seo.md`.

### CBOP
CBOP is the public employment offices' job database, run by the Ministry of
Family, Labour and Social Policy. An integration API for external parties
exists. Whether a private board may take offers from it, how, and on what
licence, is unknown: the instruction document was unreadable and the gov.pl
page said nothing about it. Next step: ask the Ministry.
https://oferty.praca.gov.pl/portal/instrukcja_pobierania_danych_z_cbop.pdf

### Scraping private boards
- The Polish act of 27 July 2001 on the protection of databases, and
  Directive 96/9/EC behind it, give a database maker an exclusive right to
  extract and reuse a substantial part of its contents. It needs a
  substantial investment and lasts 15 years. Secondary:
  https://redakcja.parp.gov.pl/storage/publications/pdf/299987d1e4230131db6ab8f763332f64.pdf
- CV-Online Latvia v Melons (CJEU, C-762/19, 3 June 2021) concerned a
  specialised job-ad search engine. The court held that its copying can
  infringe the database right where it adversely affects the maker's
  investment. This is our exact scenario. Read only from secondary
  summaries, not the judgment:
  https://www.scl.org/12290-cjeu-search-engine-copying-of-databases-infringes-sui-generis-right-where-it-adversely-affects-database-maker-investment/
- A PARP guide names the database act and the unfair competition act as the
  relevant statutes for scraping. Only its search snippet was read:
  https://www.parp.gov.pl/component/content/article/83315:web-scraping-jak-prawidlowo-korzystac-z-tresci-dostepnych-w-internecie
- No Polish ruling on scraping job or classified portals was found. One
  Szczecin appeal court case on a public vehicle database found that only an
  insubstantial part was used. Snippet only.
- What the sites say in `robots.txt` (read 2026-12-09):
  - theprotocol.it and pracuj.pl: the same Cloudflare notice. It reserves
    text and data mining rights under Article 4 of Directive 2019/790, sets
    `ai-train=no`, and disallows many AI crawlers.
  - justjoin.it: allows crawling but disallows its API and some paths.
  - solid.jobs: allows all, and names GPTBot, ClaudeBot and Google-Extended
    as allowed.
  This shows each site's stance. It does not decide what is lawful.
- Job ads can contain personal data (a recruiter's name or email). Copying
  them also raises GDPR questions. Not researched.

Recommendation: do not scrape private boards. If aggregation is ever
considered, get a legal opinion first. Backlog entry 21 already tracks the
open legal questions.

## Not verified
- CBOP terms and whether private boards may use it.
- The full CJEU judgment and its effect on a Polish aggregator.
- Polish case law on scraping portals, and the PARP guide's full text.
- Indeed's rules for non-applicant-tracking-system job boards, and Jooble's
  XML requirements and fees.
- Whether employer-authorized import is practical or accepted by employers.
- Which supply route gives enough volume to launch.
