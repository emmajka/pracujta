# Search request method: GET, POST or QUERY

- Scope: global
- Last checked: 2026-12-15

Which HTTP method a search endpoint should use, and what standards and
products say. Nothing here is built or decided. Confidence labels are
explained in `README.md`.

## Standards
- RFC 9110 calls GET the primary mechanism of information retrieval and "the
  focus of almost all performance optimizations". GET is a safe method:
  essentially read-only. Verified, read directly:
  https://www.rfc-editor.org/rfc/rfc9110.html
- RFC 9110 says content in a GET request "has no generally defined
  semantics", cannot change the target of the request, and may make some
  implementations reject it as a possible request smuggling attack. A client
  should not send it unless the server has said it is supported. So a GET
  with a body is not an option. Verified, same source.
- RFC 10008 defines the `QUERY` method, published in June 2026. It is a safe,
  idempotent request that carries its query in the body. Its introduction
  lists why a long query in the URI is a problem: size limits that are not
  known ahead (the core spec recommends supporting at least 8,000 octets),
  the cost of encoding data into a URI, URIs that are logged more often than
  content and end up in bookmarks, and every combination of inputs becoming a
  distinct resource. It names POST as the common workaround and says that
  with POST it is not apparent that the request is safe and idempotent.
  Verified, read directly: https://datatracker.ietf.org/doc/html/10008
- No standard says which method search must use.

## Products
| Product | Method | Confidence |
|---------|--------|------------|
| Elasticsearch | GET and POST. GET with a body is not supported by all HTTP libraries, so any GET API that needs a body also accepts POST | secondary, from a search summary of its API conventions: https://github.com/elastic/elasticsearch/blob/master/docs/reference/api-conventions.asciidoc |
| Meilisearch | both, documented as equivalent | verified: https://www.meilisearch.com/docs/reference/api/search/search-with-post and https://www.meilisearch.com/docs/reference/api/search/search-with-get |
| Algolia | the search API lists POST endpoints only. Only the page menu was read | verified, menu only: https://www.algolia.com/doc/rest-api/search/search-single-index |
| justjoin.it | the page URL is `?keyword=java+scala`, reported by the owner on 2026-12-15. That is the website's address. Its call to its own backend was not looked at | reported by the owner |

## Privacy
OWASP and CWE-598 say that data in a query string can end up in browser
history, referrer headers and server and proxy logs. Their examples are
passwords and tokens, not search text. Secondary, from search summaries:
https://owasp.org/www-community/vulnerabilities/Information_exposure_through_query_strings_in_url
and https://cwe.mitre.org/data/definitions/598.html. Whether what a candidate
types counts as personal data is a legal question that was not researched.

## What this means for our design
Analysis, to be decided, not a decision.
- `POST /v1/search` with a JSON body fits. The input will hold the text and
  lists and ranges (filters, sort, cursor), which JSON carries and a query
  string needs a custom encoding for. This is our reasoning.
- A shareable URL is the web page's job. The page can keep the text in a
  `keyword` parameter and call the service through the API with a POST.
- `GET /v1/suggest?q=&limit=` stays a GET: a short prefix and a limit, with
  nothing nested.
- A text box that uses `&&`, `"` and `+` needs a URL encoder when it travels
  in a query string. A JSON body has no such traps.
- POST responses are not cached by HTTP intermediaries, and a client does not
  retry a POST on its own. Caching happens in the caller on its own key.
- `QUERY` is the standards-correct fit. Whether Go's HTTP client, axum and
  the proxies we would use handle it is not verified.

## Not verified
- Support for `QUERY` in Go's `net/http`, axum, hyper and common proxies.
- What justjoin.it sends to its backend, and what Typesense and Stripe use.
- Whether search text is personal data under GDPR.
- The text of RFC 9110 section 4.1: the 8,000-octet figure is read from RFC
  10008's quote of it.
