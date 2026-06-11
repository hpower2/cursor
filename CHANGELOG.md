# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Seek-predicate builder** (`SeekKey`, `Column`, `Direction`, `Dialect`):
  generate the row-wise `WHERE (a,b) > (?,?)`-style seek predicate and matching
  `ORDER BY` from a typed composite key, with per-column `ASC`/`DESC`, forward and
  backward paging, and dialect-aware placeholders for `database/sql` (`?`) and
  `pgx`/`lib-pq` (`$N`). Golden tests assert exact SQL strings.
- **HMAC-signed cursors** (`SignedCodec`): sign cursor tokens with
  HMAC-SHA256 so they cannot be forged or probed; tampered or wrong-key tokens are
  rejected with `ErrTampered` on decode.
- **`net/http` query-param helper** (`ParseParams`, `LimitConfig`, `PageParams`):
  parse `?cursor=&limit=` with default and max caps, clamping the limit safely
  (including a usable zero-value config).
- **GraphQL Relay adapter** (`Connect`, `Connection`, `Edge`, `PageInfo`): build a
  spec-compliant `pageInfo` (`startCursor`, `endCursor`, `hasNextPage`,
  `hasPreviousPage`) and `edges` from a page result.
- **Runnable example**: a REST endpoint paginating a `(created_at, id)`-sorted
  table via the seek builder against an in-memory fake data source, showing the
  exact SQL the builder emits (`example_postgres_test.go`).

### Previously (v0.1)
- Initial v0.1 implementation: keyset (cursor) pagination with opaque cursor
  encode/decode and a `Slice` batch-to-page helper. See [ROADMAP.md](ROADMAP.md)
  for what comes next.
