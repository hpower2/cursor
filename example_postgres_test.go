package cursor_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"time"

	"github.com/hpower2/cursor"
)

// event is a row in our imaginary `events` table, sorted on (created_at, id).
type event struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Title     string    `json:"title"`
}

// seekPos is the cursor payload: the (created_at, id) of the last row on a page.
type seekPos struct {
	CreatedAt time.Time `json:"c"`
	ID        int64     `json:"i"`
}

// fakeDB is an in-memory stand-in for Postgres. It holds rows already ordered by
// (created_at, id) and applies the seek predicate the same way the database would,
// so the example runs with no live DB while exercising the real builder output.
type fakeDB struct {
	rows []event
}

// query mimics executing the SELECT the builder helps assemble. after is nil for
// the first page. It returns up to limit+1 rows so the caller can detect HasMore.
func (db *fakeDB) query(after *seekPos, limit int) []event {
	var out []event
	for _, r := range db.rows {
		if after != nil {
			// Forward seek on (created_at ASC, id ASC):
			//   (created_at > c) OR (created_at = c AND id > i)
			past := r.CreatedAt.After(after.CreatedAt) ||
				(r.CreatedAt.Equal(after.CreatedAt) && r.ID > after.ID)
			if !past {
				continue
			}
		}
		out = append(out, r)
		if len(out) == limit+1 {
			break
		}
	}
	return out
}

// Example_postgresREST shows a REST endpoint paginating an (created_at, id)-sorted
// table with the seek-predicate builder, and prints the exact SQL the builder
// emits for the pgx dialect.
func Example_postgresREST() {
	// The seek key the endpoint paginates on, most-significant column first.
	seek := cursor.NewSeekKey(
		cursor.Column{Name: "created_at", Dir: cursor.Asc},
		cursor.Column{Name: "id", Dir: cursor.Asc},
	)

	// Show the exact SQL fragments the builder produces (pgx "$N" placeholders).
	// startArg=1 leaves the LIMIT placeholder to follow the seek args.
	pred, nextArg := seek.Predicate(cursor.Dollar, false, 1)
	orderBy := seek.OrderBy(false)
	fullSQL := fmt.Sprintf(
		"SELECT id, created_at, title FROM events WHERE %s ORDER BY %s LIMIT %s",
		pred, orderBy, cursor.Dollar.Placeholder(nextArg),
	)
	fmt.Println("first-page SQL:")
	fmt.Println("  SELECT id, created_at, title FROM events ORDER BY", orderBy, "LIMIT $1")
	fmt.Println("next-page SQL:")
	fmt.Println(" ", fullSQL)

	// Seed the fake data source (already ordered by created_at, id).
	base := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	db := &fakeDB{rows: []event{
		{1, base.Add(0 * time.Minute), "signup"},
		{2, base.Add(1 * time.Minute), "login"},
		{3, base.Add(1 * time.Minute), "click"}, // same timestamp as id=2; tie broken by id
		{4, base.Add(2 * time.Minute), "logout"},
		{5, base.Add(3 * time.Minute), "purchase"},
	}}

	// The HTTP handler: parse ?cursor=&limit=, run the seek query, return a page.
	handler := func(w http.ResponseWriter, r *http.Request) {
		params := cursor.ParseParams(r, cursor.LimitConfig{Default: 2, Max: 50})

		var after *seekPos
		if params.Cursor != "" {
			var pos seekPos
			if err := cursor.Decode(params.Cursor, &pos); err != nil {
				http.Error(w, "bad cursor", http.StatusBadRequest)
				return
			}
			after = &pos
		}

		batch := db.query(after, params.Limit)
		page, err := cursor.Slice(batch, params.Limit, func(e event) (any, error) {
			return seekPos{CreatedAt: e.CreatedAt, ID: e.ID}, nil
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Stable output for the example: ids of the page plus the next cursor flag.
		ids := make([]int64, len(page.Items))
		for i, e := range page.Items {
			ids[i] = e.ID
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ids":      ids,
			"has_more": page.HasMore,
			"next":     page.Next,
		})
	}

	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	// Page 1.
	resp1 := fetch(srv.URL + "/events?limit=2")
	fmt.Printf("page1: ids=%v has_more=%v\n", resp1["ids"], resp1["has_more"])

	// Page 2, using the cursor returned by page 1.
	next := resp1["next"].(string)
	resp2 := fetch(srv.URL + "/events?limit=2&cursor=" + next)
	fmt.Printf("page2: ids=%v has_more=%v\n", resp2["ids"], resp2["has_more"])

	// Page 3 (final).
	next2 := resp2["next"].(string)
	resp3 := fetch(srv.URL + "/events?limit=2&cursor=" + next2)
	fmt.Printf("page3: ids=%v has_more=%v\n", resp3["ids"], resp3["has_more"])

	// Output:
	// first-page SQL:
	//   SELECT id, created_at, title FROM events ORDER BY created_at ASC, id ASC LIMIT $1
	// next-page SQL:
	//   SELECT id, created_at, title FROM events WHERE (created_at > $1) OR (created_at = $2 AND id > $3) ORDER BY created_at ASC, id ASC LIMIT $4
	// page1: ids=[1 2] has_more=true
	// page2: ids=[3 4] has_more=true
	// page3: ids=[5] has_more=false
}

// fetch is a tiny helper that GETs a URL and decodes the JSON body.
func fetch(url string) map[string]any {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		panic(err)
	}
	return out
}
