# Search box that understands words, and fetching on intent

- Status: idea
- Date: 2026-12-10
- Scope: global

The owner's wish, from looking for jobs often: search for several skills at
once ("java or scala or rust or golang") and for a skill and a place in one
box ("java wroclaw"), without saving one filter per skill. At justjoin.it
the box takes one skill, and the sidebar OR works only for the 15 most common
tools (`research/search.md`).

The idea, in three parts:
- Parse the typed words against known lists of skills and places and turn
  each match into a visible chip. The rest stays free text. The user sees
  what was understood and removes a chip with one click. This answers the
  risk that a place or skill word means something else, such as a company name.
- Suggest skills, positions, companies and places while typing, with counts.
  Choosing a suggestion adds a chip and keeps the others.
- Fetch results ahead when the user shows intent, such as a highlighted
  suggestion or an exact skill match, not for every prefix. Debounce, cancel
  the older request and ignore a late answer. Keep the old results visible
  and swap them with a short fade, only when the answer was slow. Keep the
  state in the URL, and respect reduced motion.

Open questions:
- What does a chip do for a word that is both a skill and a place or a
  company? (`Go` is one example.)
- Can the suggestions come from a small in-memory list, or do they need the
  engine (backlog entry 38)?
- Is the filter an OR within one field by default, and how is the choice shown?

Related: backlog entry 39 for the query rules, `search-chips-as-typed-terms.md`
for chips written as typed terms in the text, and no web component exists
yet.
