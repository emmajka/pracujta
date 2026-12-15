# Rust HTTP stack for the search service

- Scope: search
- Last checked: 2026-12-15

Which crates the search spike uses for HTTP and JSON, and what we measured.
Nothing here is decided: whether search is a Rust service at all is backlog
entry 44. Confidence labels are explained in `market.md`. "Measured" means our
own run. The benchmark programs were throwaway code in a scratch folder and
were not kept, so a number can be repeated only by writing them again.

## Crates
Last 90 days of downloads and number of dependents, from the crates.io API,
read on 2026-12-15. Verified.

| Crate | Version | Downloads | Dependents | Note |
|-------|---------|-----------|------------|------|
| tokio | 1.54.2 | 376M | 90,195 | async runtime |
| axum | 0.8.9 | 205M | 11,934 | HTTP framework on hyper and tower |
| hyper | 1.13.1 | 350M | 6,632 | HTTP implementation under axum |
| actix-web | 4.23.1 | 14.7M | 1,836 | |
| reqwest | 0.13.5 | 322M | 34,984 | HTTP client |
| ureq | 3.6.0 | 109M | 5,942 | blocking client |
| serde_json | 1.0.157 | 533M | 135,965 | JSON |
| simd-json | 0.19.0 | 8.3M | 270 | parses from a mutable buffer |
| sonic-rs | 0.5.12 | 3.6M | 248 | needs `-C target-cpu=native` for its fast path |
| serde_json_borrow | 0.9.0 | 198K | 10 | |
| rkyv | 0.8.18 | 43M | 857 | a Rust-only binary format |
| opensearch | 2.4.0 | 607K | 18 | official client, built on reqwest |

- Third-party sources put actix-web 5% to 15% ahead of axum on a trivial JSON
  endpoint, and they conflict. The TechEmpower table could not be read.
  Unverified.
- sonic-rs publishes parsing that is 2 to 3 times faster than serde_json on
  large files, and a slow fallback without the CPU flag. Vendor, not
  rechecked by us on our payloads.
- rkyv has no use at our boundaries: the API and the service talk JSON, and
  OpenSearch answers JSON. Our reasoning.
- OpenSearch supports CBOR and SMILE for most operations, not confirmed for
  `_search`. Its gRPC search API is experimental and "not recommended for
  production". Secondary, from search summaries.
- axum and `reqwest::Response::json()` both need an owned (`DeserializeOwned`)
  type, so they cannot borrow from the body. Our reading of their APIs.

## Features that are needed
Removing each in a scratch copy on 2026-12-15, then running `cargo check`.
Measured.
- axum `http1` and `tokio`: without either, `axum::serve` does not exist.
- axum `json`: without it, `axum::Json` does not exist.
- tokio `rt-multi-thread`: without it, `#[tokio::main]` fails, because its
  default flavor is the multi-threaded one.
- tokio `net` and `macros` compile without being listed, because axum's
  `tokio` feature turns them on (crates.io feature list, verified). We list
  them anyway, since our code uses them directly.

## JSON parsing and serializing
Measured. Setup: i7-13650HX, one core pinned with `taskset -c 2`, release
build, rustc 1.100.1, serde_json 1.0.157, median of 51 samples, two runs with
up to 25% difference between them. The payloads were synthetic, not from a
real OpenSearch.

| Response size | Borrowed (`Cow`) | Owned (`String`) | Untyped `Value` |
|---------------|------------------|------------------|-----------------|
| 5 KB | 7.3 to 7.6 us, 21 allocations | 10.2 to 10.7 us, 96 | 28 to 30 us, 459 |
| 19 KB | 25 us, 28 | 34 to 35 us, 283 | 109 to 125 us, 1,586 |
| 56 KB | 88 to 108 us, 69 | 101 to 107 us, 1,179 | 325 us, 5,066 |

- A request `{"text": ...}` parsed into a `String` took 40 ns with 1
  allocation, and into a `Cow` 27 ns with none. With `\"` escapes in the text
  both took about 100 ns with 4 allocations. A plain `&str` field fails on
  escapes.
- Serializing a 463-byte query took about 430 ns, with no measurable gain
  from a reused buffer. Building and serializing took 525 to 838 ns.

## The text parser
Measured on the same machine. The build profile, the pinning and the number
of samples were not recorded, so treat the ratios as the result, not the
nanoseconds. Queries of 45 and 919 bytes.

| Variant | 45 bytes | 919 bytes | Allocations |
|---------|----------|-----------|-------------|
| chars, `Vec<Vec>` (the one we use) | 160 ns | 3,660 ns | 8 and 110 |
| bytes, `Vec<Vec>` | about the same | about the same | |
| flat `Vec` | about 114 ns | about 1,680 ns | 3 and 10 |
| iterator | 58 to 68 ns | not measured | 0 |

Scanning bytes instead of characters gave no meaningful gain. The shape of
the output did. The flat list was not adopted.

## Tokio scheduler: current_thread or multi_thread
Question: is a single-threaded runtime better for us?

Sources:
- Tokio's docs call the multi-thread scheduler a work-stealing pool that
  "tends to be the ideal configuration for most applications", with one
  worker per core by default. Verified:
  https://docs.rs/tokio/1.54.2/tokio/runtime/index.html
- withoutboats argues that Tokio's default already uses one thread per core,
  and that the real difference is partitioning data per core. Verified, read:
  https://without.boats/blog/thread-per-core/
- Reports of large `current_thread` wins on hand-off benchmarks: a Criterion
  issue (about 187 ns against 35 us), a Tokio discussion on oneshot channels,
  and a Quinn issue (71% less CPU). Secondary, from search summaries, the
  pages were not read in full:
  https://github.com/bheisler/criterion.rs/issues/819,
  https://github.com/tokio-rs/tokio/discussions/5963,
  https://github.com/quinn-rs/quinn/issues/1433
- A Rust forum answer says multi-thread can give lower tail latency in web
  servers, because stealing keeps one slow task from blocking others, and
  suggests comparing `multi_thread` with one worker to `current_thread`.
  Secondary: https://users.rust-lang.org/t/dont-fully-understand-tokio-multithreaded-runtime-benefits/113393

Measured. Setup: i7-13650HX. The server was pinned with `taskset` to one
thread of each of 1, 2, 4 or 6 P-cores. The load generator was a Rust program
on the E-cores 12 to 19, with 64 keep-alive connections over loopback, each a
blocking thread. Each run lasted 4 s after a 0.5 s warm-up, and the whole
matrix ran twice (pass 1 / pass 2). The handler was axum with a JSON body
`{"text": "rust java OR scala -php \"team lead\""}`, our parser, and a JSON
answer. Release build, rustc 1.100.1. Requests per second, with p99 latency
in brackets.

| Setup | Handler only | 2 ms wait and a 19 KB parse |
|-------|--------------|-----------------------------|
| current_thread, 1 core | 206k (358 us) / 199k (369 us) | 11.7k (8.4 ms) / 13.6k (8.4 ms) |
| multi_thread, 1 worker | 200k (373 us) / 187k (408 us) | 11.5k (8.6 ms) / 13.6k (8.1 ms) |
| multi_thread, 4 workers | 393k (442 us) / 504k (245 us) | 15.1k (6.3 ms) / 15.8k (6.0 ms) |
| one current_thread per core, 4 | 396k (284 us) / 533k (242 us) | 15.8k (5.2 ms) / 17.1k (5.2 ms) |
| multi_thread, 6 workers | 383k (554 us) / 580k (235 us) | 15.9k (5.8 ms) / 16.6k (5.2 ms) |
| one current_thread per core, 6 | 553k (217 us) / 610k (207 us) | 17.1k (4.6 ms) / 17.8k (4.5 ms) |

- The 2 ms wait stands for an OpenSearch round trip, and the parse stands for
  reading its answer (100 hits and 5 facets of 30 buckets, borrowed). Both
  are synthetic.
- A wait-only workload (2 ms sleep, no parse) tied at 17k to 20k requests per
  second in every setup. The 64 connections and the sleep set that limit, so
  it says nothing about the server and is left out of the table.
- On one core the two schedulers are within 7% in the handler-only run, and
  equal within the noise in the parse run (11.7k and 11.5k, then 13.6k and
  13.6k). With more cores both gain 1.5 to 3 times.
- One runtime per core (`SO_REUSEPORT`, each listener on its own current-thread
  runtime) had the lower p99 in 11 of 12 matched pairs. The throughput gap
  went from 44% in pass 1 to 5% in pass 2 at 6 cores. The same setup differed
  between the two passes by up to 51% (multi_thread, 6 workers, handler only:
  383k and 580k), so small gaps mean nothing.
- We kept `rt-multi-thread` and `#[tokio::main]`. The per-core design costs
  more code, and the measured gain is small and noisy.

## Not verified
- Anything against a real OpenSearch, or with bursty and uneven requests,
  which is where work stealing should help.
- Loopback only. The load generator on E-cores may limit the top rates.
- The TechEmpower numbers, and sonic-rs on our payloads.
- Whether CBOR or SMILE works for `_search`.
- How many workers a container should get: `worker_threads` defaults to the
  CPU count.
