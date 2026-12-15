# Search query syntax

- Status: in progress
- Scope: global
- Date: 2026-12-15

What the text of the search box means. The text grammar is built, in
`search/src/query/text.rs`, with its tests. The sections marked Proposed are
not built. The page and the search service both depend on this file. The
contract is `search-service-contract.md`, which the owner changes.

## Built: the text grammar
| Text | Meaning |
|------|---------|
| `java scala` | Every word must match. A space means AND. |
| `"team lead"` | A phrase. A quote that is never closed ends at the end of the text. |
| `-php`, `!php`, `NOT php` | Exclude the word or phrase. `NOT` applies to the next term only. |
| `AND`, `&&` | Ignored, because a space already means AND. |
| `OR`, `\|\|` | Joins the next required term to the group of the previous one. |

Rules:
- Operators are capitals only: `AND`, `OR`, `NOT`. Lowercase `and`, `or` and
  `not` are ordinary words, so a job text that contains them does not turn
  into an operator (our reasoning).
- A quoted or excluded operator word is a plain word: `"java OR scala"` is
  one phrase, and `-OR` excludes the word `OR`.
- A stray operator is ignored (`java OR`, `OR java`), and repeated ones
  collapse (`java AND AND scala`).
- `OR` binds tighter than the implicit AND, so `java OR scala berlin` means
  (java OR scala) AND berlin. LinkedIn documents the opposite order, with AND
  tighter than OR (`research/search.md`).
- There are no parentheses. Groups are flat.
- Parsing never fails. Any text gives a query, and blank text gives an empty
  one.

The result is `TextQuery { required, excluded }`. Each inner list of
`required` is one OR group. Every group must match, and no `excluded` term
may match. A term is a word or a phrase and borrows the input text.

Examples, from running the parser on 2026-12-15:

| Text | Groups (each is one OR group) | Excluded |
|------|-------------------------------|----------|
| `java scala` | `[java]` `[scala]` | none |
| `java OR scala berlin` | `[java, scala]` `[berlin]` | none |
| `a OR b OR c d` | `[a, b, c]` `[d]` | none |
| `java NOT php` | `[java]` | `php` |
| `NOT -php java` | `[java]` | `php` |
| `java and scala` | `[java]` `[and]` `[scala]` | none |
| `"java OR scala"` | `["java OR scala"]` | none |
| `-OR java` | `[java]` | `OR` |
| `java OR` | `[java]` | none |
| `java OR OR scala` | `[java, scala]` | none |
| `skill:java` | `[skill:java]`, one plain word | none |
| blank text | none | none |

The tests are the `parses` table and `odd_input_does_not_panic` in
`search/src/query/text.rs`.

## Proposed: mapping to the engine
Not built. A query builder for this was written and tested in a scratch copy
on 2026-12-15, comparing its JSON with the expected JSON. It was not kept in
the repo and never ran against OpenSearch.
- Each required group is one `must` clause. A group of several terms is a
  `bool` with `should` and `minimum_should_match: 1`.
- A word is a `multi_match` over the text fields (placeholder: title and
  description). A phrase is the same with type `phrase`.
- Each excluded term is a `must_not` clause. Blank text is `match_all`.
- A group of one term sets `zero_terms_query: "all"`. OpenSearch documents
  the default as `none` (multi-match docs, not rechecked when writing), so a
  word that the analyzer removes entirely, such as a stop word, would match
  nothing and empty the page.

## Proposed: typed terms for chips
The idea is `ideas/search-chips-as-typed-terms.md`. A chip is written
`kind:value` in the text, and the value is a word or a quoted phrase, such as
`skill:java` or `place:"new york"`. Today `skill:java` is one plain word.
- Only kinds on a registry count. An unknown kind, such as `c++:` or
  `http://x`, stays a plain word, so parsing still never fails.
- A typed term is an exact match on its kind's field. It is never an
  operator, and it takes part in OR groups and exclusion:
  `skill:java OR skill:scala place:berlin`, `NOT skill:php`, `-skill:php`.
- Operator chips exist only in the page.
- Open: the registry, free values, and how an id with spaces is quoted
  (backlog entry 54).

## Proposed wording for the contract
For the `text` field of `POST /v1/search`: "Words, quoted phrases, and the
operators `AND`, `OR`, `NOT` (capitals only), `&&` and `||`. A leading `-` or
`!` excludes a word or phrase." The contract is the owner's file. A session in
`search/` proposes this and does not edit it (backlog entry 55).
