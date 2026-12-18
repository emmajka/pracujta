# Fields of work and categories

- Status: not built
- Scope: api/jobs
- Date: 2026-12-18

How a posting says what kind of job it is, how fields of work such as IT and
healthcare relate to categories such as backend, and how skills link to
fields. The decision is 0016. The posting fields are in
`job-posting-fields.md`, and the pattern this follows is `locations.md`. This
document describes a plan: no table or code exists yet (backlog entries 67
to 69).

## The model
- A category is a row of `categories` with a code and one optional parent.
  A root is a field of work (IT, healthcare). A leaf is what a posting
  points to, and it can be an occupation, such as warehouse worker. The depth
  is not fixed.
- In text and in the UI a root is a "field of work". Code has no separate
  name: a root is a category with no parent. If code ever needs a name for it,
  use `vertical`. `domain` is out, since it is the layer name.
- A posting has one category to start with, stored as a row of
  `job_posting_categories`. The limit is a domain rule, so raising it later
  needs no migration and no change to stored data.
- The category is required at submit and optional in a draft, like the
  skills. (proposed)
- The title stays free text. Skills stay a separate table, as they hold a
  large vocabulary with aliases that employers pick by typing.
- The field of a posting follows from its category: the root of the path.

```sql
CREATE TABLE jobs.categories (
    code        text        PRIMARY KEY,
    parent_code text        REFERENCES jobs.categories (code),
    position    smallint    NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz
);
-- category_names (category_code, language, name): primary key on the first
-- two. A name is stored only where it differs by language, and a missing one
-- falls back to the default language (per 0002).

CREATE TABLE jobs.job_posting_categories (
    job_posting_id uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position       smallint    NOT NULL,
    category_code  text        NOT NULL REFERENCES jobs.categories (code),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz,
    PRIMARY KEY (job_posting_id, position),
    UNIQUE (job_posting_id, category_code)
);
CREATE INDEX job_posting_categories_category_code_idx
    ON jobs.job_posting_categories (category_code);

CREATE TABLE jobs.skill_categories (
    skill_code    text NOT NULL REFERENCES jobs.skills (code),
    category_code text NOT NULL REFERENCES jobs.categories (code),
    PRIMARY KEY (skill_code, category_code)
);
```

`position` on `categories` is the order among siblings. This SQL is the
proposal. Once the migrations exist, they are the source of truth.

## Codes
A code is a plain lowercase slug, in the same format as a skill code (at most
64 characters), and is unique across the whole tree. Names are data, not
code (per 0002).

## Who checks what
The database holds keys, `NOT NULL` and uniques, and nothing else, as for
the locations (0011). The domain holds the rules:
- the code is present, well formed and exists
- the category is a leaf, which means it has no children. The use case looks
  the code up through a port, together with whether it has children, and
  passes both to the domain.
- exactly one category at submit, and at most one in a draft, for now

The cost: a hand-written SQL edit can store a posting on a category that is
not a leaf, and the database will not stop it. The seed has its own checks
(backlog entry 68): no cycles, and every parent exists.

## Skills and fields
- A skill links to any number of categories, in practice roots, through
  `skill_categories`. A skill with no link is universal, such as Excel,
  English or a driving licence.
- The link filters and ranks suggestions. It is never a validation rule:
  create does not refuse a skill because of the posting's field. A hospital
  may need a Java developer.
- With a field selected, suggestions show the linked and the universal
  skills, widen on their own when nothing matches, and offer "show all
  skills". The link is a field on the skill document in the suggestions
  index (backlog entry 58).
- The links come from our seed for the obvious cases. Once postings exist,
  suggestions also rank a skill by how often postings of the field carry it.
  A hard filter is added only if the ranking is too noisy. Deriving links
  from ESCO was not chosen: its coverage and essential or optional marking
  are unverified (`../research/job-taxonomy.md`).

## Source and curation
- The first tree is our own and small: the IT branch, with leaves such as
  backend, frontend, fullstack and mobile (the No Fluff Jobs groups in
  `../research/search.md`). ESCO's occupations are finer than a job board
  needs, and the licence of its dataset is unverified. ISCO-08 and ESCO stay
  possible sources for later fields.
- We curate the tree. It is a seed file in the repo, loaded after the
  migrations, and each change is a reviewed commit. Employers cannot add
  categories. A missing one reaches us by a contact route, and an admin tool
  is not planned.
- Proposed: a category is never deleted, and a merge keeps the old code as
  an alias. Create looks codes up before its transaction, so a removed one
  would fail on the foreign key (the same gap as skills, entry 64).
- Proposed: the seed never adds children to a category that a posting uses.
  To split one, a migration first moves its postings to the new leaves.

## Search
- The index document of a posting carries its leaf and the ancestors of the
  leaf, so one filter serves the field and any level below it.
- The UI has a field selector from day one (owner, 2026-12-18), listing the
  roots with "all fields" as the default. It scopes the suggestions and the
  categories of the filter panel. With IT alone it has one choice.
- The request parameter and the panel are open (backlog entry 69).

## Not decided
- Several categories per posting, and which one a card shows first.
- An ISCO-08 code per category for Google's `occupationalCategory`
  (backlog entry 68).
- Credentials such as a driving category or a medical licence (entry 65).
- Employer industry (NACE), another axis (`../research/job-taxonomy.md`).

## Build state
Built: `domain/category` (the leaf check, with the code rules from
`domain/validation`), migrations
`00007` and `00008` (`categories` with `code` and `parent_code`, and
`job_posting_categories` with its index), the two repos, and the `categories`
field of the create request. The use case looks the codes up through
`CategoryRepo` and saves the row in the same transaction as the posting.
The tables are empty until the seed, so until then the API knows no code.

Not built: a category in the response, "required at submit", `category_names`,
the sibling `position`, `skill_categories` and the seed (backlog entries 68
and 69).

## Related
Decisions 0011 and 0016, `locations.md`, `job-posting-fields.md`,
`../ideas/skills-categories-and-domains.md`, `../research/job-taxonomy.md`,
backlog entries 47, 58, 63, 64 and 65 to 69.
