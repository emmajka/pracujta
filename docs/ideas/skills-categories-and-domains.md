# Skills, categories and domains as separate things

- Status: idea
- Date: 2026-12-17
- Scope: global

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
- Whether a skill with no domain link means all domains.
- Which role words are categories and which are skills, such as architect.
- How the filter panel changes with the domain.
- Who curates the lists (question 9 in `design/job-posting-fields.md`).

Related: `other-domains-medicine-veterinary.md`,
`search-chips-as-typed-terms.md`, and "Proposals from the 2026-12-17
discussion" in `research/search.md`.
