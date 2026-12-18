# Skills, categories and domains as separate things

- Status: idea
- Date: 2026-12-17
- Scope: global

Decided on 2026-12-18: one tree of categories, one leaf per posting and
skills linked to fields (decision 0016, `design/categories.md`). The text
below is the history, and where it differs, the decision wins.

The first version is IT, and other fields come later (`vision.md`). Search
chips, the posting form and the filter panel need a clear answer to what a
skill is. The owner's examples show three different things, so the idea is to
model them apart from the start.
- Domain: a field of work, such as IT, medicine or veterinary. A selector above
  the search box scopes the suggestions and categories.
- Category: what kind of job it is, such as backend, surgery or dermatology.
  The employer picks it. It is the normalized role, because titles vary by
  whim ("Java developer", "Java engineer"). The No Fluff Jobs groups (backend,
  frontend, fullstack, mobile) are of this kind (`research/search.md`).
- Skill: what the person must know or do, such as `java`, `apache-spark`,
  `project-management` or `system-architecture`. A plain code, never a version.
- The title stays free text, searched as words.

Shape, proposed: separate tables, not one table with a type. A category has
one domain and a skill can have several, so one parent column cannot hold
both. A foreign key from a posting could not check the type of the row it
points to. Slice 6 of backlog entry 47 keeps `skills` to a code only, and a
skill-to-domain join table can follow without changing postings. A posting
stores its categories, and its domain follows from them. Places are one table
(decision 0011) because a place is one kind of thing at several levels, and
these three are not.

Open questions:
- How many categories a posting may have. One to start?
- Whether categories form a tree, such as medicine, surgery, cardiac surgery.
- Whether a skill with no domain link means all domains. Proposed: yes (see
  the 2026-12-18 block).
- Which role words are categories and which are skills, such as architect.
- How the filter panel changes with the domain.
- Who curates the lists (question 9 in `design/job-posting-fields.md`).

## Added 2026-12-18: layers for every kind of job
Research: `research/job-taxonomy.md`. The board will hold all kinds of jobs,
such as a secretary, a construction worker or a veterinary doctor, so the
layers were checked against official classifications and non-IT boards.
- Revised proposal: one tree of categories instead of separate domain and
  category tables. A field such as IT or healthcare is a root, a child is a
  narrower category, and a leaf can be an occupation such as warehouse
  worker. The depth is not fixed. This answers "whether categories form a
  tree" below, and it follows decision 0011. The domain selector in the UI
  shows the roots. A posting points to one leaf to start with.
- Skills stay a separate table, as above.
- Credentials, later: a driving category, a forklift licence, a sanitary
  booklet, a medical licence. They are legal gates, not skills. Until they
  have their own kind they can be skills, and splitting them out later does
  not change postings.
- Conditions of the offer are attributes, not a taxonomy: start now, no
  experience, shifts, weekends, students welcome, seasonal. The test: a
  skill is something the candidate knows, and an attribute is a term of the
  offer. Seniority, work time, contract and work model are attributes
  already.
- Employer industry (NACE) is another axis, deferred.
- Naming: a `domain` entity would sit next to the `domain` layer and give
  `domain/domain`. Use "field" or "root category" in docs, and `vertical` if
  code needs a name. Nothing is renamed yet: `vision.md` and
  `design/job-posting-fields.md` still say "domain" until entry 63 decides.
- ESCO may seed the lists (entry 64), if its licence and Polish labels pass
  a check.
- Skills and fields, proposed: with a field selected, a candidate or an
  employer typing "jav" in medicine should not be offered `java`. A skill
  can link to several fields (a join table such as `skill_categories`,
  later, which changes no posting), and a skill with no link is universal,
  such as Excel, English or a driving licence. This answers "whether a skill
  with no domain link means all domains" below.
  - Suggestions show the linked and the universal skills, widen on their own
    when nothing matches, and offer "show all skills". A hospital may need
    a Java developer.
  - The link is not a validation rule: create never refuses a skill because
    of the posting's field. It lives in the suggestion read model, as a
    field on the skill document (entry 58).
  - Where links come from, to decide: curated (entry 64), learned from use
    by ranking a skill by how often postings of the field carry it (needs
    postings), or derived from ESCO's skill to occupation links, whose
    coverage and essential or optional marking are unverified. Start with
    ranking by use plus curated links for the obvious cases, and add a hard
    filter only if the ranking is too noisy.

Related: `other-domains-medicine-veterinary.md`,
`search-chips-as-typed-terms.md`, and "Proposals from the 2026-12-17
discussion" in `research/search.md`.
