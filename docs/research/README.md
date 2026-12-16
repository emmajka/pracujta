# Research

Sourced facts that designs and decisions rely on. One file per topic, named
`<slug>.md`. A finding is not a decision: decisions go to `../decisions/`.

## Format
- Header: `# Title`, then `- Scope:` (`global` or a component) and
  `- Last checked: YYYY-MM-DD`, the last day its claims were checked.
- An opening paragraph: what the file answers, and what it is not, such as
  legal or tax advice, or a decision.
- Each claim names its source, a URL where there is one. A claim that is
  not verified carries its label. A page that may change gets the date it
  was read.
- Our own reading of a source says so ("Our reading, not verified").
- Optional: `## What this means for our design`, proposals only.
- Last section: `## Not verified`: what could not be checked.
- Wrap lines at 80 characters. URLs may exceed it.

## Confidence labels
- verified: read on the owner's own page or in the owner's own release.
- secondary: reported by a third party, or read from a summary of the source.
- vendor: from a vendor that sells a product in this market. Not independent.
- unverified: not checked, or sources conflict.
- measured: our own measurement. The file says how and when. It holds for
  that day only.

## Rules
- Before adding a file, list the titles and extend the file whose topic
  fits.
- Update `Last checked` when claims are added or checked again.
- A new file gets a line in the index of `../README.md`.

## List the titles
```bash
grep -m1 '^# ' docs/research/[a-z]*.md
```
