# Spec: The category of a posting

- Status: approved
- Scope: api/jobs
- Backlog: entry 67
- Serves: J1 step 1; epic requirement 1
- Design: `design/categories.md` ("The model", "Who checks what")

## Goal
The create request takes `categories`, at most one leaf code of the category
tree (per 0016). It is checked, saved with the posting in one transaction,
and refused with the usual validation errors. Create still needs a title only.

## Out of scope
- The seed, names, sibling order, `skill_categories`, the "Other" leaf of a
  field (entry 68). The table stays empty and tests insert rows.
- Required at submit (entry 16), a response field, edits of a live posting,
  more than one category, the selector and the search filter (entry 69).

## Done when
Step 1, the domain (`domain/category`):
- [ ] `TestNew_AcceptsLeafOrNone`: given leaf `backend`, or none, then pass.
- [ ] `TestNew_RejectsBadCode`: given `` then `required`, `Backend` then
  `invalid_format`, 65 characters then `too_long`, each at `categories[0]`.
- [ ] `TestNew_RejectsTooMany`: given 2 codes, then one `too_long` at
  `categories`.
- [ ] `TestNew_RejectsUnknown`: given a code outside the known set, then
  `unknown_value` at `categories[0]`.
- [ ] `TestNew_RejectsNonLeaf`: given `it`, known and not a leaf, then
  `not_allowed` at `categories[0]`.
Step 2, the migrations and repos (integration):
- [ ] `TestCategoryRepo_GetLeafByCodes`: given `it` with child `backend`,
  when asking `it`, `backend`, `nope`, then `it` is no leaf, `backend` is,
  and `nope` is missing.
- [ ] `TestJobPostingCategoryRepo_Create`: given `backend`, when saved and
  read back, then position 0 holds it. A second category is refused.
Step 3, the use case, handler and docs:
- [ ] `TestCreateJobPosting_SavesCategories`: given a known leaf, then the
  repo gets it, in the same transaction.
- [ ] `TestCreateJobPosting_NonLeafCategory`: given a root, then
  `not_allowed` at `categories[0]` and nothing is saved.
- [ ] `TestCreateJobPosting_CategoriesFail_RollsBack`: given a repo error,
  then no posting row remains.
- [ ] `TestCreateJobPostingHandler_Categories`: given `categories` in the
  body, then 201, and a bad item answers with `categories[i]`.
- [ ] The checks in `api/CLAUDE.md` pass.

## Steps
One commit each: 1. the domain rules. 2. Migrations `00007`, `00008` and the
repos. 3. The use case, request field and docs.

## Notes
- Pattern: skills (`domain/skill`, `skill_repo.go`, migrations `00005`/`6`).
- Owner, 2026-12-18: the request carries no field, it follows from the leaf.
  A root or middle node gets `not_allowed`. An array of one, so a higher
  limit later breaks no client. No response field.
- `categories` has `code` and `parent_code` only. `GetLeafByCodes` returns
  `map[string]bool`, true for a leaf, with an `EXISTS` on children.
- Closing docs: `job-posting-fields.md`, `categories.md` (built state, no
  names or position yet), `api/CLAUDE.md` (`domain/category`), entries 47, 67.
