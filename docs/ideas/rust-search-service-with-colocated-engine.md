# A Rust search service with its engine on the same host

- Status: idea
- Date: 2026-12-10
- Scope: global

The owner's idea: search is the product's centerpiece, so build the search
service in Rust to save milliseconds, and run the search engine (for example
OpenSearch) on the same server as that service to cut the network hop.

What the sources say (`research/search.md`):
- About 0.1 s feels instant to a user. The engine's own time can be a few
  milliseconds, and the user's network trip and page rendering come on top.
  A thin service around an engine adds little work, and the language of that
  service is not where time goes. Our estimate, not measured.
- A vendor's OpenSearch production profile gives half the RAM to the heap and
  leaves the rest to the file cache, and starts at 3 cluster-manager and 3
  data nodes. A service on the same host would compete for that memory, and
  the pair would fail, restart and deploy together. The last point is our
  reasoning, not a source.
- A Rust service would be a second language and toolchain next to the Go
  modular monolith (decision 0001), and a network service boundary from the
  first day.
- A Rust search engine itself, in memory, is a different idea. It was set
  aside for now because it rebuilds tokenizing, stemming, ranking and facets.

Open questions:
- What would the service compute that the engine does not?
- What is the latency target (for example p95 end to end), and who measures it?
- Is Rust wanted for speed, which needs a benchmark first (backlog entry
  38), or as a language choice for the project?
