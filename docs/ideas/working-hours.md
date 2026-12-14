# Working hours on a posting

- Status: idea
- Date: 2026-12-14
- Scope: global

The owner's idea: let a posting say when the work happens. Some say "start
between 7 and 9 CET", "until 21:00 to overlap a US client" or "core hours 9 to
15", and others say nothing. A candidate often has to dig it out of the
description. Backlog entry 50.

A possible shape, proposed and not agreed:
- One optional window per posting: a type, a start, an end and a time zone.
- Types: `flexible_start` (start any time in the window), `core` (be available
  through the window) and `fixed` (work exactly these hours).
- The time zone is a name such as `Europe/Warsaw`, not "CET", so daylight
  saving is handled.
- Shown on the posting, "not specified" when empty. No search filter at first.

Why no filter at first: if few postings fill the field in, a filter hides most
jobs or lets the unknown ones through. Optional details often stay empty: of
208 hybrid offers read on justjoin.it, only 33 carried an office schedule
(`../research/market.md`).

Google lists working hours among the things the description should include
(`../research/seo.md`).

Open questions:
- Whether it is worth building.
- It would be an exception to the rule that structured fields are only what a
  search result card shows (`../design/job-posting-fields.md`).
- One window cannot say both a flexible start and core hours.
- Whether a filter comes later, and how it compares time zones.
