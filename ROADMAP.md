# cursor — Roadmap

> **North Star:** become the pagination layer for Go — the library that makes correct, fast keyset pagination the default across REST, GraphQL, and gRPC, and grows into a small query engine for "give me the next N rows, stably, at any scale." Start by encoding a cursor; end as the standard nobody has to think about, the way a good HTTP router is invisible infrastructure.

Pagination is deceptively deep: `OFFSET` is a performance and correctness trap, keyset is the right answer, and yet every team re-derives the composite-key seek by hand and gets the edge cases wrong. There is no canonical Go solution that spans the wire formats people actually use. That gap is the opportunity.

---

## The arc

### Phase 1 — Complete the primitive (now → 3 months)
- **v0.1 (shipped):** opaque cursor encode/decode, `Slice` (batch → page).
- **v0.2 — the seek builder:** generate the `WHERE (a,b) > (?,?)` predicate and matching `ORDER BY` from a typed key — composite keys, per-column ASC/DESC, `NULLS FIRST/LAST`, dialect-aware SQL for `database/sql` and `pgx`. (Turns it from helper to solution.)
- **v0.3 — bidirectional:** prev/next, before/after, first/last, "has previous."
- **v0.4 — safety:** HMAC-signed cursors (no forging/probing), versioned cursor schema, optional expiry.

### Phase 2 — Meet every wire format (3 → 9 months)
Same engine, every API style.

- **GraphQL Relay connections:** `edges`, `pageInfo`, `endCursor` — drop-in spec compliance.
- **REST helpers:** `?cursor=&limit=` parsing with caps/defaults, `Link` headers, standard envelopes.
- **gRPC pagination:** `page_token`/`page_size` per AIP-158, interceptors.
- **ORM/builder adapters:** `sqlc`, `ent`, `gorm`, `bun`, raw `pgx` — keyset that fits the tool you already use.

### Phase 3 — Pagination as infrastructure (9 → 18 months)
Beyond a single table.

- **Heterogeneous & federated cursors:** paginate a merge of multiple sources/services behind one stable cursor.
- **Search & vector results:** stable pagination over Elasticsearch/OpenSearch and vector-DB result sets, where keyset is genuinely hard.
- **Streaming exports:** cursor-driven, resumable bulk export (resume an interrupted 50M-row dump from the last cursor).
- **Deterministic snapshots:** consistent pagination across an isolated read snapshot for reports.

### Phase 4 — Performance & correctness leadership (18 → 30 months)
- Property tests proving "page forward through a dataset under concurrent writes visits every row exactly once."
- Index-advisor: given a sort key, recommend the covering index; lint anti-patterns.
- Benchmarks vs. `OFFSET` at p50/p99 across page depth, published as the reference.

### Phase 5 — Standard & ecosystem (30 months+)
- Publish a **cursor token + pagination envelope spec** so cursors interoperate across services and languages; reference SDKs beyond Go.
- Codegen plugin (protoc/`sqlc`) that emits typed, paginated list endpoints from schema.

---

## Sister projects this spawns
- **`relay`** — GraphQL connection helpers.
- **`pageclient`** — typed client-side "fetch all pages" / infinite-scroll helpers (Go, then TS).
- **cursor codegen** — generate paginated endpoints from proto/SQL schema.

## Moonshots
- Make `OFFSET` pagination a lint error in Go codebases.
- One cursor that transparently pages a federation of microservices.

## Near-term good first issues
- Two-column seek-predicate builder + golden SQL tests.
- HMAC-signed cursor option.
- `net/http` query-param helper with limit clamping.
- GraphQL `pageInfo` adapter.
- Example: REST endpoint paginating Postgres on `(created_at, id)`.

## Non-goals
- Not a full query builder — it owns the pagination clause, not your whole `SELECT`.
- Cursors stay opaque; they encode sort keys, never secrets.
