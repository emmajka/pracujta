# Map view for postings

- Status: idea
- Date: 2026-12-17
- Scope: global

The owner wants a map of postings. It also answers the distance question
without a radius search, which the owner finds rarely useful: people look in
their own city, and the map shows how far a job is.

The idea:
- A map next to the list, with one pin per posting location. Show the pay on
  the pin, as KAYAK does with hotel prices (`research/search.md`).
- Later, a drawn area instead of a radius, as Rightmove offers. Not for the
  first version.
- Pins need coordinates. The locations design plans them for cities
  (`design/locations.md`), so a city centre is enough at first. A street
  address would need geocoding, which is not decided.
- Remote and area postings have no pin. They stay in the list.

Open questions:
- Does a city-level pin mislead when the real address is elsewhere in the
  city?
- Which map provider, and what it costs. Not researched.
- Does moving the map filter the list, or only show it? Not researched.
- Mobile layout: a tray over the results, as NN/g advises for filters.

Related: backlog entry 51 (the places seed), `pay-in-context.md`.
