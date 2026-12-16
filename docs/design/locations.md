# Locations

- Status: in progress
- Scope: api/jobs
- Date: 2026-12-15

How a posting says where the work happens, and how the places it points to
are stored. The fields and their rules are in `job-posting-fields.md`. The
decision is 0011. What is built is listed under "Build state".

## The model
- A place is a row of `locations`: a city, a region, a country or a group.
- A site is a city with an optional street address, where the job has an
  office or hybrid work. The cap of 10 counts sites.
- A group is a named set of places, such as the EU, Europe or the Tri-City
  (Trójmiasto: Gdansk, Gdynia and Sopot). Its members are rows of
  `location_members`. A group never holds another group, so there is no
  recursion. The seed keeps it so and the database does not check it.
- A posting has one row of `job_posting_locations` per work option. A row says
  which place and which work model: `office`, `hybrid`, `remote` or
  `office_access`. The work models of a posting are not stored, they follow
  from the rows.
- A row for a city may carry a street address and, for `hybrid`, the office
  days. A row for a country or a group is remote.
- Several offices in one city are several rows with different street
  addresses. An office and hybrid work at one address are two rows.
- The row with the lowest `position` is the primary one, which a card shows
  first, such as "Warsaw +2". (proposed)
- `population` is empty unless the loader finds it in the source. Its only
  use is to rank suggestions, so "Wro" offers Wroclaw before a village. It is
  here and not only in the index, because the index must be rebuildable from
  PostgreSQL (backlog entry 58). (proposed)

```sql
CREATE TABLE jobs.locations (
    code         text             PRIMARY KEY,
    type         text             NOT NULL
        CHECK (type IN ('city', 'region', 'country', 'group')),
    parent_code  text             REFERENCES jobs.locations (code),
    country_code text             REFERENCES jobs.locations (code),
    latitude     double precision,
    longitude    double precision,
    population   bigint,
    created_at   timestamptz      NOT NULL DEFAULT now(),
    updated_at   timestamptz
);
-- location_members (group_code, member_code): primary key on both.
-- location_names (location_code, language, name): primary key on the first
-- two.

CREATE TABLE jobs.job_posting_locations (
    job_posting_id  uuid        NOT NULL REFERENCES jobs.job_postings (id),
    position        smallint    NOT NULL,
    location_code   text        NOT NULL REFERENCES jobs.locations (code),
    work_model      text        NOT NULL
        CHECK (work_model IN ('office', 'hybrid', 'remote', 'office_access')),
    street_address  text,
    hybrid_min_days smallint,
    hybrid_max_days smallint,
    hybrid_period   text        CHECK (hybrid_period IN ('week', 'month')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz,
    PRIMARY KEY (job_posting_id, position),
    CONSTRAINT job_posting_locations_option_key UNIQUE NULLS NOT DISTINCT (
        job_posting_id, location_code, work_model, street_address)
);
```

`NULLS NOT DISTINCT` exists since PostgreSQL 15 (release notes 15.0). It makes
an empty street count as a value, so two rows with the same work model and
city and no street collide. The docs do not describe this for a constraint on
several columns, so an integration test confirms it.

This SQL is the proposal. Once the migrations exist, they are the source of
truth for the exact SQL.

## Codes
- A country uses its ISO 3166-1 alpha-2 code, such as `PL`. Kosovo is `XK`.
  CLDR and GeoNames both carry it, and GeoNames gives it the ISO number 0.
  Whether ISO assigns it was not checked.
- A continent, a subregion and the world use the code of CLDR, the Unicode
  Common Locale Data Repository: `001` is the world, `150` Europe and `419`
  Latin America. The EU is `EU`.
- Groups that CLDR does not have (EMEA, APAC, the EEA, Schengen) get our own
  code of three letters or more, with a published list of members. No standard
  list of EMEA or APAC was found.
- A city or region is `gn-` and its GeoNames ID. The prefix keeps it apart
  from a CLDR number such as `150`.
- A region is identified by its GeoNames ID, not by its GeoNames admin code,
  because GeoNames says "Most adm1 are FIPS codes".
- The codes are text and the database does not check their format.

## Example rows
The IDs after `gn-` are made up.

| code | type | parent | country | name |
|------|------|--------|---------|------|
| `PL` | country | | | Poland |
| `gn-9001` | region | `PL` | `PL` | Mazovia |
| `gn-9002` | city | `gn-9001` | `PL` | Warsaw |
| `gn-9003` | region | `PL` | `PL` | Pomerania |
| `gn-9004` | city | `gn-9003` | `PL` | Sopot |
| `SG` | country | | | Singapore |
| `gn-9005` | city | `SG` | `SG` | Singapore (no region) |
| `EU` | group | | | European Union |
| `001` | group | | | World, with every country as a member |

- A city's parent is its region, or its country when it has no region.
- `country_code` is filled on cities and regions and empty on countries and
  groups. It saves climbing the parents to find the country.

A posting with two offices in Warsaw, hybrid in Sopot and remote from Poland:

| position | location | work model | street | days |
|----------|----------|------------|--------|------|
| 0 | `gn-9002` | office | A Street 1 | |
| 1 | `gn-9002` | office | B Street 2 | |
| 2 | `gn-9002` | hybrid | B Street 2 | 1 to 2 a week |
| 3 | `gn-9004` | hybrid | | to be agreed |
| 4 | `PL` | remote | | |

Hybrid days: both empty means "to be agreed". Otherwise a minimum, an optional
maximum above it, and a period.

## Who checks what
The database holds keys, `NOT NULL`, uniques and one-column value lists, and
nothing else (owner, 2026-12-15). Every other rule is in the domain:
- office, hybrid and office access need a city, and remote needs a country or
  a group
- hybrid fields only on hybrid rows, and no street address on a remote row
  (a remote row is never a city)
- no same work model, location and street twice. The database has a unique
  key for this too, and an empty street counts as a value: an office with no
  street and an office on A Street in one city are two different rows.
- days and period come together, the maximum is above the minimum, and the
  days stay within 1 to 4 a week or 1 to 16 a month
- the world (`001`) stands alone among the remote rows
- office access needs at least one remote row
- at most 10 sites and 50 remote rows, and 80 rows in all, so a list that is
  too long gets one error instead of one per row (the 80 is proposed)
- a code is present, at most 32 characters and has no control characters or
  invalid UTF-8, since PostgreSQL rejects NUL and the lookup would fail
- every code exists. The use case looks the types of the codes up through a
  port and passes them to the domain, which does the check.

The cost: apart from the unique key, a bug or a hand-written SQL edit can
store a row that the domain would refuse, and the database will not stop it.
The seed has its own checks (backlog entry 51):
- the world holds every country
- a city's country code matches its parents
- coordinates are on cities only, and both or neither
- no group holds a group

## Office access (trial)
The owner's idea (2026-12-15): some remote employers, such as outsourcing
companies, keep an office that staff may use if they want a place to work. It
is voluntary and it is not the client's office. The owner had not seen it on a
job board and first called it "cowork". Two web searches, in English and in
Polish, found no board with it. That says nothing about demand, and it may
prove a dud that nobody fills in.
- It is the work model `office_access` on a city row, next to `office`,
  `hybrid` and `remote`. It means "an office you may use, never required".
- The domain requires at least one remote row with it, because it is not a way
  to work on site.
- It is a value of its own because "remote, with an office in Warsaw" written
  as a remote row plus an office row would show up for people who search for
  office work. A separate value keeps the filters honest.
- The name says what it is. "Cowork" may read as a paid coworking membership.
- Google has no markup for it that we found, so it appears on the page only.
- If employers do not use it, we drop it. The cost is one value in the domain
  and one in the `work_model` check.
- Open: whether employers use it, whether candidates filter by it, and how a
  card words it.

## Where the data comes from
Read on 2026-12-15.

| Content | Source | Terms |
|---------|--------|-------|
| Countries, continents, subregions, `EU`, and their names | CLDR: https://github.com/unicode-org/cldr-json | Unicode License v3: commercial use is allowed and a notice is required (https://www.unicode.org/license.txt) |
| Cities, regions, coordinates, city names | GeoNames: https://www.geonames.org/export/ | CC BY 4.0, credit required, "as is" with no warranty of accuracy |
| The EEA and Schengen | The lists at https://www.efta.int/eea and https://home-affairs.ec.europa.eu/policies/schengen/schengen-area_en | Official lists, 30 EEA states and 29 Schengen states when read |
| Polish localities, districts, streets | TERYT: https://eteryt.stat.gov.pl/eTeryt/english.aspx | Free and public. No named licence found. No coordinates |

- CLDR holds the geographic tree (world, continent, subregion, country) and
  the groupings `EU`, `EZ` and `UN`. We load the tree as groups, flattened to
  countries.
- GeoNames' country file mentions dissolved countries (`CS`, `AN`) in its
  header. The seed must not load them.
- CLDR's world also holds codes that are not countries. Its group `QO` holds
  `AQ`, `AC`, `CP`, `DG` and `TA`. What counts as a country is decided in
  backlog entry 51.
- GeoNames' city files are cut by population (over 500, 1,000, 5,000 or
  15,000) or by administrative seat. Which one we load is open.
- TERYT is not used now. It lists districts of Warsaw and parts of cities,
  which boards show next to the city, but we need coordinates for radius
  search and it has none.

## Search
Boards search by a city with a radius, by a named area such as the Tri-City,
and for remote jobs by region (Europe, EMEA, APAC, the Americas). The sources
are in `../research/market.md`, "Several locations and work models". So the
index needs, for each place of a posting:
- the city with its coordinates, and its region and country from the
  `country_code` and the parent
- the remote areas with groups expanded to countries, and a flag for the world

Names for typing are not in the postings index. They belong to the
suggestions index (backlog entry 58), which is built from `location_names`.
That table keeps only the languages of the product (per 0002), so alternate
spellings and exonyms are open (backlog entry 52).

A group's members can change, and a live posting keeps the group it was
posted with. A change of members therefore needs a reindex of the postings
that use the group.

## Markup for Google
The mapping is in `job-posting-fields.md`, and what Google says is in
`../research/seo.md`. What matters for storage:
- Every `jobLocation` must have `addressCountry`. That is the city's
  `country_code`.
- Google says "Include as many properties as possible". We store no postal
  code for now, because it costs the employer more form work. That is our
  trade-off, not Google's rule, and it may lower the markup's quality.
- Google's examples of applicant locations use a state, but we do not use
  regions as remote areas (open question 12 in the fields doc).

## Not decided
- The seed: files, countries, credits, member lists (backlog entry 51).
- Cities with the same name, type-ahead on names, districts (backlog entry
  52).
- Retired places and changing groups (backlog entry 53).
- Regions as remote areas and `office_access` (open questions 12 and 13 in
  `job-posting-fields.md`).
- The UK, Great Britain and England (parked by the owner).

## Build state
Built: the domain rules above, except the database ones. `domain.NewDraft`
takes the location rows and the type of each code, and
`domain.LocationCodes` lists the codes to look up. `jobs.locations` exists
with `code`, `type` and the two timestamps, and `jobs.job_posting_locations`
as above. The create request takes locations (`job-posting-fields.md`). The
use case looks the codes up through `LocationRepo`, checks them, and saves
the posting and its rows in one `InTx`. Each table has its own repo (owner),
and each row is one `INSERT`.

Not built: the other columns of `locations`, `location_members`,
`location_names`, the submit rules and locations in a response. Nothing fills
`jobs.locations` until the seed loader (backlog entry 51), so until then the
running API knows no code.

## Related
Decision 0011, `job-posting-fields.md`, backlog entries 45, 47, 51, 52 and 53,
`../research/market.md`, `../research/seo.md`.
