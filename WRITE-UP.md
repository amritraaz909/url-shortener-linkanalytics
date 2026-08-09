# Design Write-Up

## 1. What I asked the AI to do vs. decided myself

I came in with the layered architecture decided — config → types → store contracts → core
business logic → db/postgres → webserver/gin — and five design decisions locked in: base62
counter-based codes, idempotent duplicate URLs, custom aliases with a 409 on conflict, upfront URL
validation, and 301 redirects. Before writing code I had Claude Code review that architecture. It
flagged my first draft — TLS handling, log rotation, rate-limiting middleware, a speculative
`Cache` dependency — as more scaffolding than a 3-4 hour, judgment-scored exercise warranted; I
agreed and cut those, keeping a thinner version of the same skeleton. From there, implementation
went layer by layer, gated behind an explicit go-ahead each time. Claude wrote essentially all of
the Go and SQL, but I set the contract for each layer up front — schema fields, base62 worked
examples, hit-count behavior — and checked the result (build, vet, live curl, later the test suite)
before treating a layer as done.

## 2. Where I overrode or corrected the AI's output

Most corrections were about not letting instructions from an earlier, more generic scaffold
override the real architecture once it existed. A later schema requirement and base62 spec I
handed over both referenced paths from that first draft (`migrations/001_init.sql`,
`service/service.go`). Rather than have Claude follow them literally, I had it check for conflicts
first — both times the work already existed under the real architecture (`database/migration/`,
`core/base62.go`), and I chose to extend/test those instead of creating a second source of truth.
I also insisted on verification over self-report: rather than trust that generated SQL and Go
compiled cleanly, I had it stand up a throwaway Postgres, apply the migration, and hit the live
endpoints with curl before calling anything done — which caught a leftover test-server process
still holding a port, and a `go.mod` directive pinned to a bleeding-edge Go release that would've
forced an unneeded toolchain download for a grader.

## 3. Biggest trade-offs

**Base62(sequence) vs. random codes vs. hashing.** A dedicated Postgres `SEQUENCE`, base62-encoded
on read, over random codes (needs a collision-retry loop that gets costlier as the table fills) or
a truncated hash (reintroduces collision risk). Full reasoning in "Why Base62?" below.

**Idempotent duplicates vs. a new code every time.** Re-shortening the same URL returns the
existing code, enforced with a partial unique index (`original_url WHERE is_custom_alias = FALSE`)
rather than app logic. Custom aliases are exempt, so a URL can have both an auto code and a
separate named alias. Concurrency behavior covered below.

**Postgres over SQLite or in-memory.** In-memory fails "persist mappings" and loses everything on
restart. SQLite would have been lighter, but the guarantees above lean on Postgres's atomic
sequences and partial unique indexes under real concurrent load, and it matches the stated stack.

## 4. What's missing / what I'd do with another day

No rate limiting, no link expiration, no auth. `hit_count` is tracked but not exposed — there's no
`GET /stats/{code}`. Tests are base62 unit tests plus a Postgres integration suite; I'd add handler
tests against a faked `store.DBOperations` for faster, DB-free error-mapping coverage. With more
time: a caching layer in front of hot redirects, and load-testing the horizontal-scaling story —
the sequence-based counter is already safe across instances since atomicity lives in Postgres, not
app memory, but that's unverified under real multi-instance load.

## Anticipated questions

**Why base62?** 62^6 already gives ~56 billion codes — plenty of headroom — and base62
(0-9, a-z, A-Z) is the standard choice for URL shorteners since every character is URL-safe with
no escaping. It beats random generation, which needs a collision check and retry loop that gets
more expensive as the table fills, and it beats a truncated hash (MD5/SHA), which reintroduces
collision risk through truncation. Because codes come from a Postgres `SEQUENCE` that never
repeats a value, "why won't it collide" has a provable answer, not a probabilistic one.

**What if two concurrent requests shorten the same URL?** Both attempt an insert; the partial
unique index on `original_url` (scoped to non-alias rows) lets only the first one through. The
second insert's `ON CONFLICT ... DO NOTHING` turns what would otherwise be a unique-constraint
error into a silent no-op — no transaction rollback, no error surfaced — and the app then reads
back the row that won and returns its code. Verified with a test that fires 25 concurrent shorten
calls at the same URL: exactly one row results, every run.
