# Spec: Skills, with their order

- Status: approved
- Scope: api/jobs
- Backlog: entry 47 (slice 6)
- Serves: J1 step 1; epic requirement 1
- Design: `design/job-posting-fields.md` ("Skills", "Implementation notes")

## Goal
The create request takes `skills`, skill codes in the employer's order. They
are checked, saved with the posting in one transaction, and refused with the
usual validation errors. Create still needs only a title.

## Out of scope
- The skills list, names and aliases (entries 64, 58): the table stays empty
  and tests insert rows. Domains and categories (entry 63).
- At least one skill at submit (entry 16). Per-skill level, nice-to-have,
  reordering, and edits of a live posting.

## Done when
Step 1, the domain (`domain/skill`):
- [x] `TestNew_KeepsOrder`: given `go`, `java`, when checked, then they pass
  in that order. An empty list passes.
- [x] `TestNew_RejectsBadCode`: given `` then `required`, `Java` or `c++` then
  `invalid_format`, 65 characters then `too_long`, each at `skills[0]`.
- [x] `TestNew_RejectsTooMany`: given 21 codes, then `too_long` at `skills`.
- [x] `TestNew_RejectsDuplicate`: given `go`, `go`, then `duplicate` at item 1.
- [x] `TestNew_RejectsUnknown`: given a code outside the known set, then
  `unknown_value` at its `skills[i]`.
- [x] `TestCodes`: given repeats and malformed codes, when listed, then each
  good code comes once, in order. Over 20 gives none.
Step 2, the migrations and repos (integration):
- [x] `TestSkillRepo_GetExistingCodes_ReturnsKnownCodes`: given row `java`,
  when asking `java` and `nope`, then only `java` returns.
- [x] `TestJobPostingSkillRepo_Create_StoresRowsInOrder`: given `go`, `java`,
  when read back, then positions 0, 1 hold them. `_Rejects`: a repeat fails.
Step 3, the use case, handler and docs:
- [ ] `TestCreateJobPosting_SavesSkills`: given known `go`, `java`, then the
  repo gets them in order, in the same transaction.
- [ ] `TestCreateJobPosting_UnknownSkill`: given an unknown code, then
  `unknown_value` at `skills[0]` and nothing is saved.
- [ ] `TestCreateJobPosting_SkillsFail_RollsBack`: given a skills repo error,
  then no posting row remains.
- [ ] `TestCreateJobPostingHandler_Skills`: given `skills` in the body, then
  201, and a bad item answers with `skills[i]`.
- [ ] The checks in `api/CLAUDE.md` pass.

## Steps
One commit each: 1. the domain rules. 2. Migrations `00005` (skills), `00006`
(posting skills) and both repos. 3. The use case, request field and docs.

## Notes
- Pattern: locations (`domain/location`, its port, migrations `00002`, `00003`).
- Owner, 2026-12-17: the table holds the code only, a lowercase slug (digits,
  single dashes, at most 64) such as `dotnet`. Casing like `.NET` is a name
  (entry 64). The limit 20 is a constant. A repeat is refused.
- Frontend: `skills` is an array of up to 20 codes. The response shows codes
  only, with no names until entry 64 and no list until entry 58.
- Docs at closing: add skills to the design's "Checked by the domain", and
  update entry 47 and its request fields list.
