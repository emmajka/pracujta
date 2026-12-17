# Search chips as typed terms in the text

- Status: idea
- Date: 2026-12-15
- Scope: global

The owner wants chips in the search box. Typing `jav` suggests `skill: Java`,
and choosing it turns the typed part into a chip. Operators could be offered
the same way. The question is what the search service receives for a chip.

The idea: a chip is a typed term inside the text, written `kind:value`, such
as `skill:java OR skill:scala place:berlin`. The page draws it as a chip and
turns a chip back into that text.
- Order and operators survive, so `OR` and `NOT` work between chips as they
  do between words (`design/search-query-syntax.md`).
- The request keeps one `text` field. A shared page URL restores the chips
  from its keyword parameter.
- A chip is an exact match on its kind's field. A plain word is a text match,
  so it can also hit titles, descriptions and other word forms. This is our
  reasoning, not measured.
- Operator chips (`AND`, `OR`, `NOT`) stay in the page. It offers them
  locally and inserts the word, so `/v1/suggest` returns data only.
- Without parentheses the grouping is invisible. The page could outline an
  `OR` group.

The alternative is one request field per chip kind. It loses the order, so
`NOT` before a chip and `OR` between kinds cannot be said. Fields stay right
for inputs that are not in the text box, such as a pay range.

Proposed, not decided (owner discussion 2026-12-15): only `skill` chips at
launch. Places go in a separate location filter. justjoin.it has a location
filter (`research/market.md`), and the owner describes it as a separate
window, which was not checked. Our reasoning: a place has a radius, remote
groups and work models, which a single word says poorly. The suggest list
still offers places, and picking one sets that filter. A `company` chip may
follow. The examples above use `place:` only to show the syntax. Suggestions
come from backlog entry 58.

Added 2026-12-17 (owner discussion):
- A skill is a plain code, never a version such as `java 8+`.
- Chips of one kind could be OR by default, sorted by how many match. The
  built grammar makes a space AND, so this is a rule for chips only.
- A chip could be marked "nice to have": it moves matches up and removes
  none, as Rightmove's Keyword Sort does (`research/search.md`). The
  candidate marks it, so employers fill in nothing more.
- Kinds beyond skill need `skills-categories-and-domains.md`.

Open questions:
- Which kinds exist at launch (skill, position, company, place?), and which
  index field each one maps to.
- Whether a typed `skill:rust` that no suggestion offered is accepted.
- How an id with spaces or quotes is written, such as `skill:"..."`.
- Whether two chips of one kind default to OR, as the filters do (entry 39).
- How to exclude a chip: `NOT` before it, since `-` is part of the word.

Related: `search-box-query-parsing.md`, backlog entries 54 and 58.
