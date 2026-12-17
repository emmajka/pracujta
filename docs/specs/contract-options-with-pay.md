# Spec: Contract options with pay on a draft

- Status: approved
- Scope: api/jobs
- Backlog: entry 47 (slice 5)
- Serves: J1 step 1; epic requirement 1
- Design: `design/job-posting-fields.md` ("Contract options", "Pay")

## Goal
A create request may carry contract options, each with a contract type and
optional pay. The domain checks them. The use case stores them with the
posting and its locations in one transaction.

## Out of scope
- At least one option at submit: the edit endpoint (entry 16).
- Google markup, search facets and pay conversion (open question 8).
- Reordering options, "from X" pay, "negotiable", other decimals.

## Done when
- [x] `TestNewDraft_KeepsOptionsWithoutPay`: given b2b and employment with no pay,
  when NewDraft, then both are kept in order, with no error.
- [x] `TestNewDraft_ConvertsPayToMinorUnits`: given min "20000.50" and max
  "25000", when NewDraft, then they are 2000050 and 2500000.
- [x] `TestNewDraft_AcceptsEqualMinAndMax`: given min and max "20000", when
  NewDraft, then there is no error and both are 2000000.
- [x] `TestNewDraft_RejectsIncompletePay`: given pay with a min only, when
  NewDraft, then max, currency, period and basis are each `required`.
- [x] `TestNewDraft_RejectsBadAmounts`: given min "0", "1.234", "abc" and a
  max below the min, when NewDraft, then `out_of_range` or `invalid_format`.
- [x] `TestNewDraft_RejectsBadOptions`: given an unknown type and a repeated
  type, when NewDraft, then `unknown_value` and `duplicate` on the type.
- [x] `TestSupportedCurrencies_HaveTwoDecimals`: given the supported list,
  when each currency's decimals are read, then every one has exactly two.
- [x] `TestJobPostingContractOptionRepo_CreateStoresInOrder`: given a
  posting, when Create gets employment then b2b, then positions are 0 and 1.
- [ ] `TestCreateJobPosting_StoresContractOptions`: given a valid request
  with two options, when created, then posting, locations and options exist.
- [ ] `TestCreateJobPosting_RollsBackWhenOptionsFail`: given the options
  insert fails, when created, then no posting or location row remains.
- [ ] `TestHandler_Create_Returns422ForBadPay`: given pay with min "0", when
  POST, then 422 with `contractOptions[0].pay.min` and `out_of_range`.
- [ ] The checks in `api/CLAUDE.md` pass at every step.

## Steps
One commit each.
1. Domain: the code sets, the money parse, the rules, `NewDraft`.
2. Migration `00004`, port, repo and mock.
3. Use case in the transaction, request field, handler.

## Notes
- Types: b2b, employment, mandate, specific_task, internship. Periods: hour, day,
  week, month, year. Basis: gross, net. All code sets, with a `CHECK`.
- Currencies PLN, EUR, USD, GBP, CHF live in the domain and in a `CHECK`, so a
  new one needs a migration (owner, 2026-12-17, later). Each has its
  decimals, all two. Another count fails the test above.
- One option per type, so the type list caps the count. `position` orders.
- Pay is all or nothing: min, max, currency, period, basis. Equal min and
  max means an exact amount. No pay means undisclosed (owner, 2026-12-17).
- Limits: min above zero, max not below min, two decimals, a ceiling of
  100,000,000.00 (a guess). No 3x ratio.
- Wire: decimal strings. Follow `location.go` and the location repo.
