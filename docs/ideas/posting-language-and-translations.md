# Posting language and translations

- Status: idea
- Date: 2026-12-12
- Scope: global

Two separate things, both deferred by the owner on 2026-12-12:
1. The posting's own language: one value per posting, Polish or English at
   first. The create request has a `language` field today, and it is dropped
   from `../design/job-posting-fields.md` for now. It would tell search which
   text analysis to use, such as Polish word forms (`../research/search.md`),
   and could set the language of the page.
2. Translated versions of one posting, and a way for an employer to switch the
   language of a posting.

Why it might matter: Polish and English postings sit side by side. pracuj.pl
showed English description teasers on 2026-12-11. Decision 0002 says the
product serves several languages.

Why deferred: there is no translation service, and employers are unlikely to
write several versions. That is the owner's view. No board was checked for
translated postings. Machine translation might count as an AI feature, which
the project rules exclude for now (`../../CLAUDE.md`).

Open questions:
- How search learns the text language without the field: entered by the
  employer, detected, or one configuration for all (backlog entry 45).
- Whether a nullable `language` column added later can be filled for old
  postings, for example by detection.
- Whether any board offers translated postings. Not checked.
- Who translates the labels and the postings (decision 0002).
- Whether the posting language matters for SEO. Not researched.

Related: `../design/job-posting-fields.md`,
`../design/search-service-contract.md`.
