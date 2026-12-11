# Candidate search research

- Scope: global
- Last checked: 2026-12-11

What is known about letting employers search a pool of registered
candidates, often called a CV database ("baza CV"). This is research, not
legal advice, and no lawyer has reviewed it. Confidence labels are explained
in `market.md`. Only four pages were read in full: the Indeed help page, the
Aplikuj.pl employer page, the eRecruiter offer page and the 100Hires
comparison. Everything else comes from search-result summaries and is marked
secondary or unverified. Our own inferences are marked as such.

## Do competitors have it
| Board | What was found | Confidence |
|-------|----------------|------------|
| Indeed | Resume search. Visibility is a profile setting ("Employers can find you"). The page does not say what the default is. The name shows only after the candidate replies to a message. When a candidate applies, the employer sees an email alias. | verified, except the default, which is unverified |
| Jooble | A Polish-domain page (pl.jooble.org) is reported to say employers can search the candidate database by skills, licences, availability and location. The help article could not be read (login wall). Whether it is sold or free is not known. | unverified |
| LinkedIn Recruiter | Sold per seat. Estimates: about USD 170 a month for Lite and USD 8,000 to 12,000 a year for Corporate. These are not list prices. No Polish price and no visibility rules found. | vendor |
| Pracuj.pl group | No search of an outside pool found. Strefa Pracuj.pl and eRecruiter search the applications an employer received. Candidates can send their profile to an employer's profile for future recruitments. eRecruiter's offer page lists "Talent Sourcing" without explaining it. | secondary |
| Aplikuj.pl | Claims 850,000+ registered candidates. The employer page describes an ATS and employer profiles. It does not describe a search of the pool. | verified (what the page says) |
| justjoin.it, No Fluff Jobs, theprotocol.it, OLX Praca, Praca.pl, Bulldogjob, Indeed PL | A comparison lists no CV database for any of them. | vendor |

Sources:
- https://www.indeed.com/help/job-seekers/articles/360051197532-profile-and-preferences-what-do-i-share-with-employers
- https://www.pin.com/blog/linkedin-recruiter-pricing-2026/
- https://erecruiter.pl/faq/ (search summary only)
- https://www.aplikuj.pl/dla-pracodawcow
- https://erecruiter.pl/en/offer
- https://100hires.com/polish-job-boards.html (the page dates are
  inconsistent, so its prices are unverified)

Reading:
- Employer search of a candidate pool is common abroad (Indeed, LinkedIn).
- Among the Polish incumbents no such product was found, and Jooble may have
  one. Absence from a vendor list is not proof.
- Why the Polish incumbents may skip it is our inference, not sourced: the
  legal risk, or the work of building a large enough pool.
- Honeypot and other reverse marketplaces were not researched.

## Legal points
Each point says how well it is supported. The primary texts were not re-read
in this research.

- Legal basis. Consent is the safest choice (our judgment). Guidance that
  UODO cites says keeping CVs for future recruitments needs consent
  (secondary, via https://kadry.infor.pl/kadry-dla-poczatkujacych/4637010,RODO-w-kadrach-rekrutacja-cz-1.html).
  The EDPB SME guide says consent or legitimate interest with a balancing
  test (secondary, search snippet,
  https://www.edpb.europa.eu/sme-data-protection-guide/faq-frequently-asked-questions_cs?page=3).
  Both concern one employer keeping CVs. Applying them to a platform that
  shows profiles to many employers is our extrapolation. Consent must be
  specific, informed, unbundled and as easy to withdraw as to give (GDPR
  Art. 4(11), 7(3), 7(4), from our knowledge).
- Controller roles. We would control the profiles. An employer that takes
  data becomes a controller of its own copy. Whether we are joint controllers
  is case by case. The UK ICO says it is likely when both sides set purposes
  and means (UK guidance, persuasive only,
  https://ico.org.uk/for-organisations/uk-gdpr-guidance-and-resources/employment/recruitment-and-selection/responsibility-for-data-protection-compliance-during-the-recruitment-process/).
  Terms with employers are needed, and an Art. 26 arrangement if we are joint
  controllers.
- Notice (Art. 14). An employer that gets candidate data from us, not from
  the candidate, owes a notice, at the latest within one month (our
  knowledge, not read in a source). Contacting only through the platform
  after the candidate replies may reduce the risk. That is our idea, and it
  does not remove the duty. Poland's first GDPR fine, about PLN 1m in 2019,
  was for a data broker that did not notify people whose data came from
  public sources (secondary,
  https://www.twobirds.com/en/insights/2019/poland/a-million-pln-fine-for-gdpr).
- Minimisation. Free-text fields can hold special-category data (Art. 9).
  Labour Code art. 22(1) limits what an employer may ask a candidate
  (unverified). Anti-discrimination rules for search filters were not
  researched. Our judgment: offer no filters on age, gender or similar.
- Retention. Sources conflict (secondary). UODO reportedly wants other
  candidates' data deleted after a hire. The Ministry of Digital Affairs
  points to legitimate interest. A Supreme Administrative Court (NSA) ruling
  reportedly allows keeping CVs for years. The UODO document failed to load
  (TLS error) and the PARP article on the ruling returned no text. Backlog
  entry 21 tracks this.
- Rights. Candidates can ask who received their data (Art. 15). A log of
  employer views, contacts and exports lets us answer. This is our
  recommendation.
- Automated decisions and AI. In C-634/21 (7 December 2023) the CJEU held
  that a score can itself be an automated decision when the recipient relies
  heavily on it (secondary, summaries,
  https://curia.europa.eu/jcms/jcms/p1_4213242/en). Whether it reaches a
  candidate "fit score" is our inference. The AI Act lists AI used for
  recruitment and selection as high-risk, including filtering applications
  and evaluating candidates. Sources say the high-risk date moved from
  2 August 2026 to 2 December 2027 under the AI omnibus, but they conflict on
  whether it is adopted: one says in force since 27 July 2026, another says
  not yet ratified. If it is not adopted, the obligations already apply
  (unverified, check the Official Journal). Whether a deterministic filter
  counts as an AI system was not verified. `CLAUDE.md` already rules out AI
  features for now.
- Outreach by employers. The art. 398 question is in `marketing.md`. Whether
  a recruitment message counts as commercial information was not researched.
- Security. A data protection impact assessment is likely (Art. 35, our
  inference). Scraping is a risk: the French CNIL fined a prospecting tool
  EUR 240,000, partly for Art. 12 and 14 failures (secondary,
  https://www.edpb.europa.eu/news/data-scraping-french-supervisory-authority-fined-kaspr-eu240-000_lv).

## Requirements (a proposal, nothing is decided)
- Candidate side:
  - A separate opt-in "visible to employers", off by default, apart from
    signup and from applying.
  - Structured fields: skills, locations, remote or on-site, seniority,
    availability. Fields and skill lists per domain are data (decision 0002).
  - Name and contact hidden until the candidate replies.
  - A block list per employer, such as the current employer.
  - Expiry of inactive profiles, and deletion.
- Employer side:
  - A verified employer (`verification.md`).
  - Search over structured filters only, no scoring or ranking.
  - Contact through the platform, with quotas.
  - No bulk export, and limits against scraping.
- Platform side:
  - Consent records with the text, its version and the time.
  - An audit log of employer access.
  - A retention job.
  - A data protection impact assessment and terms with employers.
- Business: employers pay only if the pool is large enough, and a new board
  has none. Revenue view: `revenue.md`.

## Not verified
- The UODO guide (TLS error) and the PARP article on the NSA ruling (no text).
- The Jooble help article (login wall) and whether Jooble sells the search.
- Indeed's default for resume visibility.
- Pracuj.pl's own employer product pages, and what "Talent Sourcing" is.
- LinkedIn's visibility rules for Polish members and any Polish price.
- The AI Act omnibus status and the Art. 14 deadline in the primary texts.
- Labour Code art. 22(1) and the anti-discrimination rules for filters.
