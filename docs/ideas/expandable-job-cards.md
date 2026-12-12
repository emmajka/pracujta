# Expandable job cards

- Status: idea
- Date: 2026-12-12
- Scope: global

On the search page a card shows the basic fields and can open its posting in
place, so a candidate reads several postings without leaving the list.
Sources and measurements: `research/list-detail-ux.md`.

Discussed on 2026-12-12. Each item is marked `owner` (agreed by the owner in
the discussion) or `proposed` (a recommendation, not confirmed). Nothing is
decided.
- The card stays a link to the detail page, as at justjoin.it and
  pracuj.pl. A separate button opens it in place. No hover trigger. (owner)
- Only above a width we choose. Below it there is no button. (owner)
- One card open at a time. (owner) Opening another collapses the first with
  no animation and corrects the scroll, so the clicked card stays where it
  was. (proposed, the owner raised the problem)
- A sticky bar in the open card with go to the page, apply and collapse.
  (owner) It closes only through that button or Escape, never by a click on
  the text. (proposed)
- The open card is in the URL, so Back and shared links keep it. (proposed)
- Apply is the employer's link at first, on-site quick apply later
  (`on-site-applications.md`). (owner) The link opens in a new tab, and how
  to apply is data on the posting. (proposed)
- Launch: plain link cards first, the expand on top, in 1.0 as a
  differentiator. (owner)
- Details are fetched on intent, not with the list: on hover, at most 3 in
  flight, cached for a short time. (owner) After a short wait, the latest
  wins, HTTP caching, focus and touch triggers, and a mark so that a prefetch
  is not counted as a view. (proposed) Fetching the whole list in the
  background was an owner idea and is not recommended. (proposed)

Open questions:
- Does an expand count as a view for employers? Decide before launch.
- In-list card or side drawer? Neither has job-board evidence. Prototype
  both, watch five job seekers, and name the success measure first.
- A stored summary is "Not now" in `design/job-posting-fields.md`, which
  cuts a teaser from the description. Is a summary needed?
- The description is plain text for now. What the card shows after the
  format changes (entry 26).
- The detail endpoint belongs to `api/`. Does the search answer carry card
  fields (`design/search-service-contract.md`)?
- The label ("Expand" or "Preview"), the width threshold, and a height cap or
  natural height on touch screens.

Related: backlog entries 26, 39, 40 and 46, and
`ideas/search-box-query-parsing.md`.
