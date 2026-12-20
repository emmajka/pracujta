# 0018: Answer every error with a JSON list of codes

<!-- Body limit: 8 wrapped lines of 80 characters, all sections together. -->

- Status: accepted
- Date: 2026-12-20
- Scope: api
- Supersedes: none

## Context
Only 422 had a JSON body. The other errors were `text/plain`, so a client
had to parse two formats.

## Decision
We will answer every error that our code writes with the JSON body
`{"errors":[{"field":"...","code":"..."}]}`. A response carries stable codes,
never message text, because the frontend picks the wording (per 0002).
`api/docs/http.md` lists the codes.

## Consequences
A client parses one shape. Renaming a code breaks it, so a code changes like
an API field.
