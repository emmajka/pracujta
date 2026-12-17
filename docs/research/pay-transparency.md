# Pay transparency in Polish hiring

- Scope: global
- Last checked: 2026-12-17

What Polish law and the EU directive require an employer to tell a job
applicant about pay, what Google reads from a posting, and what that means
for the pay and contract fields. It is not legal advice and not a decision.
Confidence labels are explained in `README.md`. All pages were read on
2026-12-17.

## Polish Labour Code, art. 18(3)ca
Source: the amending act of 4 June 2025, Dz.U. 2025 poz. 807, text
extracted from the published PDF. It is one page long.
https://dziennikustaw.gov.pl/D2025000080701.pdf
- verified: the applicant receives from the employer the pay for the
  position, its initial amount or its range, based on objective and neutral
  criteria. Where the employer is bound by a collective agreement or has a
  pay regulation, the applicant also receives its relevant provisions.
- verified: the information comes in paper or electronic form, early enough
  for an informed negotiation. The three stages are the job ad, then before
  the interview if the ad lacked it or there was no ad, then before the
  employment relationship starts. So the ad need not carry the pay.
- verified: the employer must keep ads and job titles gender-neutral and the
  recruitment non-discriminatory (art. 18(3)ca par. 3). Asking about pay in
  the current or previous employment is excluded from what an employer may
  ask about the applicant's employment history (art. 22(1) par. 1 pt 6).
- verified: the act was published on 23 June 2025 and enters into force
  after 6 months. Our reading: that is 24 December 2025. A regional labour
  office page gives the same date, and a government explainer of 14 January
  2026 says the same (secondary).
  https://zielonalinia.gov.pl/nowelizacja-kodeksu-pracy-jawnosc-wynagrodzen-i-rownosc-szans/
- verified: the article says "amount or range" (the Polish text uses "lub").
  A single figure is therefore lawful. The text does not mention a
  minimum-only figure such as "from X".
- secondary: the Bydgoszcz labour inspectorate says every offer must carry
  pay information. That conflicts with the statute text above, which says the
  ad is only the first of three stages.
  https://bydgoszcz.pip.gov.pl/aktualnosci/zmiany-w-przepisach-prawa-pracy-w-2026-roku

## EU Directive 2023/970
Source: the Commission's FAQ on the directive. The text of the directive on
EUR-Lex returned an empty response, so it was not read.
https://commission.europa.eu/document/download/828ecf2a-e13d-4346-bdca-7eccbbfe28d3_en
- verified (the Commission's own document): jobseekers have the right to
  information about the initial pay or its range, through a vacancy notice
  or before the job interview. Employers may not ask about pay history.
- verified: Member States had to transpose the directive by 7 June 2026.
- verified: the directive "a priori" does not cover self-employed workers.
  Bogus self-employed workers may be covered if they are workers in reality.
- Our reading, not verified: the Polish Labour Code rule covers an applicant
  for employment under the Code, so a B2B or civil-law contract may fall
  outside it.

## What Google reads from a posting
Source: Google's job posting guide, read to the end.
https://developers.google.com/search/docs/appearance/structured-data/job-posting
- verified: `baseSalary` and `employmentType` are recommended, not
  required.
- verified: a single figure uses `value`. A range uses `minValue` and
  `maxValue`. The page does not describe a minimum-only form. `unitText` is
  HOUR, DAY, WEEK, MONTH or YEAR, in capitals.
- verified: the salary must be the base pay given by the employer, not an
  estimate. A salary in the markup that the page does not show breaks the
  content rules.
- verified: `employmentType` takes one or more of FULL_TIME, PART_TIME,
  CONTRACTOR, TEMPORARY, INTERN, VOLUNTEER, PER_DIEM and OTHER.
- Our reading, not verified: the page does not say what to send when pay or
  contract type is unknown. It tells you to omit other properties you do not
  know, so omission is the likely rule. It does not describe a posting with
  several contract types and different pay. `baseSalary` is not described as
  repeatable.

## What competitors do
From `market.md`: justjoin.it allows "Undisclosed Salary", and solid.jobs
states that every offer carries a pay range.

## What this means for our design
The owner chose these on 2026-12-17.
- The law puts the duty on the employer and allows an amount or a range, so
  pay in the ad is optional, and a single figure needs no range.
- Pay is all or nothing per contract option: a minimum, a maximum, a currency,
  a period and a basis. Equal minimum and maximum mean an exact amount, and
  the page says so. An open-ended "from X" cannot be expressed this way.
- At least one contract option at submit, with its pay optional. No `any`
  value: an employer open to several types picks several options.

## Not verified
- The text of the directive itself.
- The guidance of the National Labour Inspectorate (PIP). Its pages dropped
  the connection twice.
- Penalties for an employer who does not comply.
- Whether the Labour Code rule reaches B2B and civil-law contracts.
- The status of the larger Polish bill that implements the directive.
- Whether a minimum-only figure meets "amount or range". We do not need it:
  our pay always has a maximum.
- How Google treats a posting with several contract types and pay figures.
