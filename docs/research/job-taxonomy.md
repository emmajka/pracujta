# Job taxonomy research

- Scope: global
- Last checked: 2026-12-18

How official classifications and job boards outside IT group jobs, which
filters non-IT jobs need, and what that means for fields, categories and
skills. It feeds backlog entry 63 and entry 64. Nothing here is decided.
Confidence labels are explained in `README.md`. All pages were read on
2026-12-18 through a fetch agent. "Verified" means the agent read the page
text itself. A claim read from a model summary of a page is "secondary".
How competitors search is in `search.md`.

## Official classifications
- ISCO-08 (ILO) is a four-level classification of occupation groups,
  dating from 2008. Source: ESCO's own page on ISCO,
  https://esco.ec.europa.eu/en/about-esco/escopedia/escopedia/international-standard-classification-occupations-isco
  (secondary: the ILO page redirected to a general index, so the group
  count per level is unverified).
- ESCO (European Commission), version 1.2.1, last update 10/12/2025
  (verified, https://esco.ec.europa.eu/en/about-esco/what-esco):
  - Three pillars: occupations, skills and competences, qualifications.
  - 3,039 occupations and 13,939 skills linked to them, in 28 languages.
    Polish is one of them
    (https://esco.ec.europa.eu/en/about-esco/escopedia/escopedia/esco-languages).
  - The occupations pillar is built on ISCO-08. ISCO gives the top four
    levels, ESCO occupations sit at level 5 and below, and each maps to
    exactly one ISCO-08 code
    (https://esco.ec.europa.eu/en/classification/occupation_main).
  - An occupation has one preferred term and several non-preferred and
    hidden terms in each language. This is the alias model of entry 64.
  - The skills pillar has four parts: knowledge, language skills and
    knowledge, skills, and transversal skills. ESCO makes no distinction
    between skills and competences
    (https://esco.ec.europa.eu/en/classification/skill_main).
  - The data can be downloaded free of charge in all 28 languages
    (https://esco.ec.europa.eu/en/use-esco/download).
  - Licence: a page on the skills pillar says content owned by the EU is
    under CC BY 4.0 unless stated otherwise
    (https://esco.ec.europa.eu/en/copyright-notice-esco-skills-competences).
    That page is about the sources of that pillar, so the licence of the
    full dataset is unverified.
  - Whether a skill is marked essential or optional for an occupation is
    unverified: that page answered with a rate limit.
- O*NET (US Department of Labor), verified
  (https://www.onetcenter.org/overview.html, "Site updated December 15,
  2026"): 1,016 occupational titles in the O*NET-SOC taxonomy, 923 of them
  with data, representing over 55,000 jobs. Licence CC BY 4.0. Descriptors
  include software skills, essential skills, transferable skills, knowledge
  and education, and work activities (secondary: only the start of
  https://www.onetcenter.org/content.html was read verbatim). It is a US
  system, and its Polish coverage was not checked.
- NACE Rev. 2 (Eurostat) is the "statistical classification of economic
  activities", released 2008
  (https://ec.europa.eu/eurostat/web/products-manuals-and-guidelines/-/KS-RA-07-015,
  verified). Our reading, not verified: it classifies what an employer
  does, while ISCO classifies a person's occupation, so an IT job at a bank
  is IT work in a financial company.

## Polish boards outside IT
Method: reading each home page. "Flat" means one level of categories on the
page.
- OLX Praca, https://www.olx.pl/praca/ (ads of 15 to 17 December 2026,
  verified). About 41 flat industries, such as construction, driver,
  warehouse, cleaning, health and security. Sub-pages exist, for example
  `/praca/administracja-biurowa/sekretariat-recepcja/`. Six form tags:
  internship, management, seasonal, seniors welcome, extra work and start
  now. Filters: contract type, working time, required experience (with "no
  experience"), CV required, special requirements, availability, place of
  work, management, online recruitment, seniors welcome, workers from
  Ukraine and skills. Special requirements include the sanitary booklet, a
  disability certificate and student status. Availability includes shift
  work, weekends and flexible hours. Cards show the driving licence
  category and a company car.
- aplikuj.pl, https://www.aplikuj.pl/ (verified). Two groups of categories:
  11 "professional categories" (such as physical work, warehouse,
  production) and about 26 more (such as medicine, education, beauty).
  Filters: work mode, contract type (including temporary agency work,
  internship and volunteering), working time, level (including manual
  worker and trainee), extras (start now, no experience, workers from
  Ukraine, only with pay) and a minimum net pay slider.
- infopraca.pl, https://www.infopraca.pl/ (verified). 17 flat industry
  tiles, with internships and student jobs as one of them. The full tree is
  behind the advanced search, which was not read. Home page filter: a
  distance from "+0 km" to "+100 km".
- praca.pl, https://www.praca.pl/ (verified for the first 39,970
  characters, secondary after that). Search form: title or keyword, town,
  and work mode, with "mobile" and "with relocation" as modes. Contract,
  working time and level appear on cards, not as filters. The lists of 19
  job titles and of places by province are from a summary (secondary).
- sprzedajemy.pl, https://www.sprzedajemy.pl/praca (verified, updated
  September 2026). 21 flat categories with counts. Filters: province,
  radius of 0 to 250 km, urgent only, verified company only, and private or
  company advertiser. Many ads come from private persons.
- Radius search is offered by infopraca.pl and sprzedajemy.pl, so non-IT
  boards do use it.
- Not readable: gowork.pl and pl.indeed.com (HTTP 403), praca.gov.pl (no
  content came back), jooble.org (it served its US site). gumtree.pl was
  not fetched.
- LinkedIn's help page on job search filters lists location, date posted,
  Easy Apply, company, experience level, employment type, applicant count
  and network (verified,
  https://www.linkedin.com/help/linkedin/answer/a507441). Job function and
  industry are not in it, so they are unverified.

## Boards for one field
- Tes (teaching), https://www.tes.com/jobs (verified). Subject (about 150),
  position, organisation type, location and distance.
- LegalJobs, https://www.legaljobs.io/ is a US salary data site, not a job
  board (verified). Its splits are state, practice area and experience
  level.
- NHS Jobs, HealthJobsUK and ConstructionJobs answered HTTP 403. No Polish
  medical, veterinary, school or transport board was read, so what those
  need beyond the filters above is unknown.

## Schema.org JobPosting
Source: https://schema.org/JobPosting, version 30.1 of 2026-09-16
(verified). It keeps these apart:
- `occupationalCategory`, preferably a code from ISCO-08 or O*NET-SOC, and
  `relevantOccupation`.
- `skills`, a defined term or text.
- `qualifications` (a credential or text), `educationRequirements`,
  `experienceRequirements` and `experienceInPlaceOfEducation`.
- `industry`, `employmentType`, `workHours` (such as night shift),
  `eligibilityToWorkRequirement`, `securityClearanceRequirement`,
  `physicalRequirement` and `sensoryRequirement`.
It has no property for a licence or registration: those fall under
`qualifications`.

## What this means for our design
Our reading, proposals only. The decision is entry 63.
1. One tree of categories, not separate tables for field and category.
   Official systems have four levels, Polish boards one or two, and a tree
   fits both. A field such as IT or healthcare is a root, and a leaf can
   play the part of an ESCO occupation, such as warehouse worker. It
   follows decision 0011, where places are one table with a parent for one
   kind of thing at several levels.
2. Skills stay a separate table: a large vocabulary with aliases and
   translations, picked by typing (entry 64).
3. Credentials as their own kind, later: a driving category, a forklift
   licence, a sanitary booklet, a medical licence. They are legal gates, not
   skills. Until then they can be skills, and the code is a plain key, so
   splitting them out later needs no change to postings.
4. Conditions of the offer as attributes, not as a taxonomy: start now, no
   experience, shifts, weekends, students welcome, seasonal. Seniority, work
   time, contract and work model already are posting fields
   (`design/job-posting-fields.md`). The test: a skill is something the
   candidate knows, and an attribute is a term of the offer.
5. Employer industry (NACE) is another axis. Defer it.
6. Naming: avoid an entity called `domain`. The word is the layer name in
   the code, so a package would be `domain/domain`, and it means a web or
   mail domain elsewhere in our research. Our reading from memory, not
   checked against a source: Go style frowns on a package name repeated in
   its path. In docs use "field" or "root category", and `vertical` if a
   name is needed in code.
7. ESCO as a source for entry 64 and the tree: skill names, Polish labels
   and aliases, and the ISCO groups. It needs a download, which is the
   owner's call, and a check of the dataset licence, the Polish labels and
   the coverage of IT skills.

## Not verified
- ISCO-08 group counts per level, the Polish classification KZiS, the list
  of regulated professions, PKD and the O*NET job families: the pages did
  not render or redirected away.
- The licence of the full ESCO dataset, whether ESCO marks skills as
  essential or optional, and the quality of its Polish labels and IT
  coverage.
- The non-IT categories of pracuj.pl, Indeed, gowork.pl, NHS Jobs and the
  Polish medical, veterinary, school and transport boards.
- LinkedIn's job function and industry filters.
- Shift and licence filters: they appeared on OLX only, so whether other
  boards offer them is unknown.
