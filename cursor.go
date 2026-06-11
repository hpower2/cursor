// Package cursor provides keyset (a.k.a. cursor) pagination helpers for Go.
//
// Keyset pagination beats OFFSET/LIMIT for large or frequently-changing data:
// it is stable under inserts and stays fast on deep pages because each query
// seeks directly to the last-seen sort key instead of counting past skipped
// rows. This package handles the fiddly parts — encoding an opaque cursor token
// and slicing a fetched batch into a page plus the next cursor.
package cursor

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

// ErrInvalidCursor is returned when a cursor token cannot be decoded.
var ErrInvalidCursor = errors.New("cursor: invalid token")

// Encode serializes v into an opaque, URL-safe cursor token. v is typically the
// sort key(s) of the last row on a page (e.g. struct{CreatedAt time.Time; ID string}).
func Encode(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Decode parses a token produced by Encode into v (a pointer).
func Decode(token string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return ErrInvalidCursor
	}
	if err := json.Unmarshal(b, v); err != nil {
		return ErrInvalidCursor
	}
	return nil
}

// Page is a slice of results plus the cursor needed to fetch the following page.
type Page[T any] struct {
	Items   []T    // up to limit items
	Next    string // cursor token for the next page; empty when HasMore is false
	HasMore bool   // whether more items exist beyond this page
}

// Slice turns a freshly fetched batch into a Page.
//
// The caller should query for limit+1 rows ordered by the same key it paginates
// on. Slice trims the extra sentinel row (used only to detect a further page)
// and derives the Next cursor from the last returned item via keyOf.
//
//	rows := db.Query(... ORDER BY created_at, id LIMIT $1, limit+1)
//	page, err := cursor.Slice(rows, limit, func(u User) (any, error) {
//	    return key{u.CreatedAt, u.ID}, nil
//	})
func Slice[T any](batch []T, limit int, keyOf func(T) (any, error)) (Page[T], error) {
	if limit < 0 {
		limit = 0
	}
	hasMore := len(batch) > limit
	items := batch
	if hasMore {
		items = batch[:limit]
	}
	page := Page[T]{Items: items, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		k, err := keyOf(items[len(items)-1])
		if err != nil {
			return Page[T]{}, err
		}
		tok, err := Encode(k)
		if err != nil {
			return Page[T]{}, err
		}
		page.Next = tok
	}
	return page, nil
}
