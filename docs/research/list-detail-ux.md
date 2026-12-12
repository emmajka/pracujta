# List and detail UX research

- Scope: global
- Last checked: 2026-12-12

What is known about showing a posting's details from the search list: a
separate page, a side pane, or a card that expands in place. Confidence
labels are explained in `market.md`. Most UX evidence here is from
e-commerce or from vendors, and none is about job boards, so it is
analogy. Our own inferences are marked.

## What competitors do
| Site | Behavior | Confidence |
|------|----------|------------|
| justjoin.it | A click on a card opens a separate page, `/job-offer/<slug>`. At 1280x800 the list page made 5 background requests of about 1 to 2.5 KB for the first cards, out of 50 in the page. The size suggests route data, not descriptions. The content was not inspected. | verified, one load |
| pracuj.pl | Cards are links to separate `...,oferta,<id>` pages. The links carry `searchId` and `ref` parameters. Some ad links open a new tab. | verified, first links read |
| LinkedIn | A two-pane view for searching and applying, which members are used to. | secondary, LinkedIn engineering blog (search snippet) |
| Indeed | A list of jobs with the selected job's details in a second pane, as a vendor describes it. | vendor |
| theprotocol.it, solid.jobs, Bulldogjob, OLX Praca | Not checked. No Fluff Jobs returned 403. | unverified |

Reading: the two Polish boards checked use separate pages. Abroad a list
with a detail pane is common. No site was found with a card that expands in
place, but not every board was checked.

Sources:
- https://engineering.linkedin.com/blog/2020/the-new-linkedin-jobs-experience
- https://engineering.linkedin.com/blog/2021/building-a-more-intuitive-and-streamlined-search-experience
- https://smartjobboard.com/blog/?p=1502 (also claims that two panes raise
  views and applications, a vendor claim)

## Measurements
Signed out, in the browser with the Performance API, one load each, on
2026-12-12. Single samples, not benchmarks.
- justjoin.it list of JavaScript offers: 50 cards, 157 KB transferred and
  1.40 MB decoded.
- One justjoin.it detail page: 6,843 characters of visible text, including
  page chrome, so the description is shorter. A card holds about 150
  characters.
- Our inference: fifty descriptions of that size would add a few hundred KB
  of text to a list that most readers never open.

## UX evidence
- Baymard, on e-commerce quick views: little use or harm for spec-driven
  products, help for visually driven ones. Back should close the quick view,
  and it should be clear it is not the full page. Paywalled, read from
  summaries. Applying this to job postings is our analogy.
  https://baymard.com/blog/ecommerce-quick-views
- WCAG 1.4.13: content shown on hover must be dismissible, hoverable and
  persistent, and touch screens have no hover.
  https://www.w3.org/WAI/WCAG22/Understanding/content-on-hover-or-focus
- WCAG 2.5.8: a target of at least 24 by 24 CSS pixels (AA). 2.5.5 asks for
  44 by 44 (AAA). Apple's 44 points and Material's 48 dp are from our
  knowledge, not checked.
  https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum
- Microsoft's master-detail guidance: the master panel is not visible on
  small screens, so essential actions must not depend on it (secondary,
  search snippet).
  https://developer.microsoft.com/en-ca/azure-devops/components/master-detail
- Nielsen Norman Group, on accordions: not always recommended on desktop,
  because they add clicks and split related content, and scrolling is often
  easier. Readers accept a click when the payoff is worth it. The articles are
  about multi-section content, not job lists, and were read from excerpts.
  https://www.nngroup.com/articles/accordions-on-desktop/
  https://www.nngroup.com/articles/accordions-complex-content/
- No published study of a detail pane or an expanding card on a job board
  was found, and none that compares a two-pane layout with a full page on
  apply rate. Only our own split test could answer that.

## Building blocks
- Google wants the JobPosting markup on the most specific page of one job,
  next to the readable description (`seo.md`). The detail page must exist
  whatever the list does.
- Clickable card: the title is the link, a stretched pseudo-element covers
  the card, and buttons sit above it with a higher `z-index`. One tab stop
  for the link. Known problem: text in the card cannot be selected. The
  overlay must be off while a card is expanded. Secondary, search snippets.
  https://inclusive-components.design/cards/
  https://developer.chrome.com/docs/modern-web-guidance/guides/ui-components/card
- Native exclusive accordion: `<details>` elements with the same `name`
  open one at a time. Chrome 120, Edge 120, Safari 17.2 and Firefox 130.
  Not tested with the card pattern above.
  https://developer.chrome.com/docs/css-ui/exclusive-accordion
- Scroll anchoring keeps the view steady when content above it changes. It
  works in Chromium and Firefox. Caniuse lists Safari on iOS as unsupported
  through 26.5, and desktop Safari was unclear. When a card above the clicked
  one collapses, the shift must be corrected in our code.
  https://caniuse.com/css-overflow-anchor
- Layout shifts within 500 ms of a click or tap are flagged `hadRecentInput`
  and left out of Cumulative Layout Shift, and MDN gives expanding an element
  as an example. A shift after that window still counts, so a card that fills
  in late (slow content) can count. Our inference: reserve the card's final
  height at once. The slow-content edge case was not found spelled out.
  https://developer.mozilla.org/en-US/docs/Web/API/LayoutShift/hadRecentInput
- A scrollable area without focusable children is keyboard focusable by
  default in Chrome, from version 130 or 132 (the sources differ). Other
  browsers were not checked. `tabindex="0"` is advised when it has focusable
  children.
  https://developer.chrome.com/blog/keyboard-focusable-scrollers

## Prefetch
- instant.page starts a preload after a hover of 65 ms by default, or on
  mousedown or touchstart. Its pages say this leaves about 300 ms before
  the click, and touch about 90 ms. Its data saver behavior differs between
  versions.
  https://instant.page/
- Speculation rules with `eagerness: "moderate"` prefetch or prerender a
  link after a 200 ms hover, or on pointer down. Chrome and Edge 121 or
  later. Firefox does not support it and Safari had it behind a flag (Chrome
  pages, possibly out of date). Unsupported browsers ignore it. It covers
  page navigation, not our own JSON calls.
  https://developer.chrome.com/blog/speculation-rules-improvements
- The `Sec-Purpose: prefetch` header is sent on browser speculative loads,
  and a server can keep them out of page-view counts. Our own `fetch()` calls
  are probably not marked (our inference), so we must mark them ourselves.
  https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Sec-Purpose

## What this means for our design
Analysis, to be decided, not a decision.
- Keep list answers lean and fetch a posting's detail on intent. This matches
  `search.md` and `ideas/search-box-query-parsing.md`.
- `design/search-service-contract.md` has the API load cards from
  PostgreSQL, so the detail endpoint belongs to `api/`.
- `design/job-posting-fields.md` lists "a stored summary" under "Not now" and
  says a teaser can be cut from the description, which is plain text for
  now. An optional employer summary would reverse that.
- Idea, untested: the list carries each posting's `rev`, and the detail URL
  includes it, so the answer never changes and can be cached for long.
  Status and apply stay live. `rev` is proposed in
  `design/job-posting-storage.md`. A cached list may carry an old `rev`, and
  `search.md` says the detail page reads live data. Open, with entry 40.
- Fetching every detail in the background was rejected: up to one extra
  request per card on every list view, and phones would not use it.
  Bounded fetching for cards in view is a later option.

## Not verified
- Desktop Safari scroll anchoring, and keyboard focus of scrollers in Safari
  and Firefox.
- Scroll latching and touch scroll chaining in a card with its own scroll
  area. Reasoned from general knowledge only.
- Whether three columns (filters, list, detail) fit a 1366 px laptop.
- What the justjoin.it prefetch responses contain.
- Whether `<details name>` works inside a stretched-link card.
- Whether job seekers prefer an in-list card, a drawer or a plain link.
- Whether the Sec-Purpose header is absent from `fetch()`.
