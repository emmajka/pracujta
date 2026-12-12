# Pay calculator for candidates

- Status: idea
- Date: 2026-12-11
- Scope: global

A small tool on a posting page that turns the employer's pay into a figure
that fits the candidate's situation. For example, "100 PLN per hour" becomes
"about X PLN a month on a flat-rate tax". The owner's idea, to add after
launch.

Why it might matter: pay is shown in different periods and bases (hour or
month, gross or net plus VAT), and candidates compare them by hand. It could
bring candidates back, in line with the pay promise in `../vision.md`.

Warnings:
- Google asks for the employer's actual `baseSalary`, not an estimate. A
  computed figure must never reach the markup, only the visible page.
- Tax and contribution rules change, and a candidate's own situation changes
  them. None of it was researched. The legal risk of showing wrong figures
  is not known.
- Hourly to monthly needs an assumption about hours a month.

Open questions:
- Which tax forms to support, and who keeps the rules current.
- How to label the result so it is not read as the employer's offer.
- Whether a calculator on the site helps ranking or only retention.

Related: `../design/job-posting-fields.md`.
