# cursor

Keyset (cursor) pagination for Go — the stable, fast alternative to `OFFSET/LIMIT`.

`OFFSET` gets slow on deep pages (the database still scans everything it skips) and shifts results when rows are inserted mid-scroll. Keyset pagination seeks straight to the last item you saw, so page 1 and page 10,000 cost the same and the order stays stable. This package handles the two annoying parts: encoding an opaque cursor token and slicing a fetched batch into a page plus the next cursor.

```go
type key struct {
    CreatedAt time.Time `json:"c"`
    ID        string    `json:"id"`
}

// Fetch limit+1 rows ordered by the SAME key you paginate on.
rows := fetchUsers(ctx, afterCursor, limit+1) // []User

page, err := cursor.Slice(rows, limit, func(u User) (any, error) {
    return key{u.CreatedAt, u.ID}, nil
})
// page.Items   -> up to `limit` users
// page.Next    -> opaque token for ?cursor=... (empty on the last page)
// page.HasMore -> whether another page exists
```

Decode an incoming cursor to build the next query's `WHERE`:

```go
var k key
if c := r.URL.Query().Get("cursor"); c != "" {
    if err := cursor.Decode(c, &k); err != nil {
        http.Error(w, "bad cursor", http.StatusBadRequest)
        return
    }
    // WHERE (created_at, id) > ($1, $2) ORDER BY created_at, id
}
```

## Why limit+1

Fetch one more row than you intend to return. If it comes back, there's another page (`HasMore=true`) and the sentinel row is trimmed; the `Next` cursor is built from the last *returned* item, not the sentinel.

## API

- `Encode(v any) (string, error)` — opaque, URL-safe token from any JSON-serializable key.
- `Decode(token string, v any) error` — parse a token; returns `ErrInvalidCursor` on garbage.
- `Slice[T](batch []T, limit int, keyOf func(T) (any, error)) (Page[T], error)` — batch → page.

Cursors are base64url-encoded JSON. They are opaque, not encrypted — don't put secrets in the sort key.

### v0.2 helpers

- **Seek-predicate builder** — generate the seek `WHERE` and matching `ORDER BY`
  from a typed composite key, with per-column `ASC`/`DESC` and dialect-aware
  placeholders (`?` for `database/sql`, `$N` for `pgx`):

  ```go
  seek := cursor.NewSeekKey(
      cursor.Column{Name: "created_at", Dir: cursor.Asc},
      cursor.Column{Name: "id", Dir: cursor.Asc},
  )
  pred, nextArg := seek.Predicate(cursor.Dollar, false, 1)
  // pred  -> "(created_at > $1) OR (created_at = $2 AND id > $3)"
  // order -> seek.OrderBy(false) == "created_at ASC, id ASC"
  // args  -> seek.Args(lastCreatedAt, lastID)  // expands to ($1,$2,$3) values
  ```

- **HMAC-signed cursors** — sign tokens so they can't be forged or probed; a
  tampered token decodes to `ErrTampered`:

  ```go
  codec := cursor.NewSignedCodec(secretKey)
  tok, _ := codec.Encode(k)
  err := codec.Decode(tok, &k) // ErrTampered if altered
  ```

- **`net/http` param helper** — parse and clamp `?cursor=&limit=`:

  ```go
  p := cursor.ParseParams(r, cursor.LimitConfig{Default: 20, Max: 100})
  // p.Cursor, p.Limit (clamped to [1, Max])
  ```

- **GraphQL Relay adapter** — build spec-compliant `edges` + `pageInfo`:

  ```go
  conn := cursor.Connect(items, func(u User) string { return enc(u) }, hasNext, hasPrev)
  // conn.Edges, conn.PageInfo.{StartCursor,EndCursor,HasNextPage,HasPreviousPage}
  ```

See `example_postgres_test.go` for an end-to-end REST endpoint paginating a
`(created_at, id)`-sorted table with the seek builder.

## Install

```sh
go get github.com/hpower2/cursor
```

## License

MIT
