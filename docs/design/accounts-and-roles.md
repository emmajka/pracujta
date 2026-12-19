# Users, employers and roles

- Status: not built
- Scope: api
- Date: 2026-12-10

How people sign in, how they act for an employer, and how roles are checked.
Nothing here is built or accepted as a decision record. The direction below
was agreed by the owner on 2026-12-10. The details are marked `proposed` or
`open`. Roadmap epic: "Employer account and verification".

## Terms
- user: a person who can sign in. It carries no business role.
- employer: the company that posts and pays. Older docs say "employer
  account" for it. We avoid "account", which also means a login or a billing
  account.
- member: a user's link to an employer, with a role.
- capacity: what a user can act as: a member of an employer, later a
  candidate or a freelancer, and staff.

## Direction (owner)
- One user per person, with no business role on it.
- Each capacity is its own record, owned by its own module.
- Roles sit on the membership. What a role may do is defined in code.
- Panels follow capacities: the employer panel shows when the user has an
  employer membership, the candidate panel when a candidate profile exists.

## Modules (proposed)
| Module | Owns | Status |
|--------|------|--------|
| `identity` | users, linked sign-in methods, sessions, email verification | M1 |
| `employers` | employers, trust level, verification state, members and roles | M1 |
| `admin` | staff members and roles | M1 |
| `candidates` | profile, applications | later |
| freelance | not shaped | later |

`identity` knows nothing about roles. Both sides need login, so it cannot sit
inside `employers`. One `users` module owning every profile would break
extractability (0001).

## Authorization (proposed)
- Authentication resolves the session to a user ID before the handler. The
  use case receives the actor and asks the owning module through an outbound
  port, for example "may this user publish for this employer?"
  (`api/CLAUDE.md`).
- A membership stores a role such as `owner`. A table in code maps roles to
  permissions such as `posting.publish`. A new permission needs no data
  migration.
- Employer-owned data is always filtered by employer, and tests cover it.
  Row-level security in PostgreSQL could be a backstop later. It would need a
  per-request setting inside a transaction (`transactions.md`). This is our
  inference, not checked.
- The lifecycle log records the user ID and the role used.
- Plain role checks first. A relationship engine such as OpenFGA is not
  needed until per-resource sharing appears.
- Removing a member removes the membership only. The person keeps their user
  and any candidate side. An employer never sees a member's candidate side.

## Membership from day one (proposed)
M1 has only the role `owner` and no invitations. The table still exists,
because agencies and several users per employer are expected, and moving from
an owner column later means rewriting every check. This is a judgment call.
The first slice of `employers` has only the employer row and is built before
sign-in. The members table comes with entry 12 (`employers.md`, entry 77).

## Sign-in security (proposed)
- Verify the email before any use of the account.
- Never link a social login to an existing user by email, unless our own
  system verified that email.
- An invitation becomes a membership only after the invitee verifies the
  email.

## Authentication method (open)
Entry 12. Whatever is chosen, we keep our own user ID and store the
provider's subject in a linked-identity row, so the provider can change.

## Candidates and freelancers (later)
- No candidate identity before on-site applications. M2 alerts are email
  double opt-in, and applying leaves the site (`../vision.md`).
- Freelance is not shaped. Posters may have no company
  (`../ideas/freelance-and-small-jobs.md`). One option: a workspace of one,
  an employer of kind `individual`, so memberships, credits and invoices stay
  uniform. Not decided.
- The domain (IT, medicine, veterinary) belongs to postings and profiles,
  not to users or employers.

## Rejected
- A role column on the user: one person is several things, and roles differ
  per employer.
- A party supertype with role tables: more than the need.
- Separate logins per capacity: simpler to seal off, but one person needs
  several logins. How competitors do it is not verified.

## Open questions
1. May a `new` employer create drafts before the manual review? The vision
   and the verification notes differ (backlog entry 35).
2. The sign-in method (entry 12).
3. The names `identity` and `user`.
4. A workspace of one for posters without a company.
5. Are credits shared by the users of one employer (epic, open question 8)?
6. Deleting a user while invoices must be kept. The rules are not verified
   (entry 21).
7. Sessions or tokens, once the web client is chosen.
8. Where `GET /me` composes the capacities, since a path belongs to one
   module.

## Evidence
Read in full: Get on Board roles
(https://www.getonbrd.com/help/what-is-the-difference-between-user-roles-in-a-company-account),
LinkedIn Page roles (https://www.linkedin.com/help/linkedin/answer/4783),
Microsoft on pre-hijacking
(https://www.microsoft.com/en-us/msrc/blog/2022/05/pre-hijacking-attacks).
From search summaries only: Auth0 organization roles, WorkOS, Upwork and
Indeed help pages, OpenFGA, AWS on row-level security, identity provider
comparisons. Most are vendor material.

## Not verified
- How pracuj.pl and justjoin.it model accounts.
- Upwork's own page (403) and Fiverr's (403).
- Session cookies against tokens.
- Whether a freelance section is an online platform under DSA Article 30.
- Professional licence checks for medicine and veterinary candidates.
