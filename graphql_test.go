package cursor

import (
	"encoding/json"
	"strconv"
	"testing"
)

type node struct {
	ID   string
	Name string
}

func TestConnectBasic(t *testing.T) {
	items := []node{{"1", "a"}, {"2", "b"}, {"3", "c"}}
	conn := Connect(items, func(n node) string { return "cur_" + n.ID }, true, false)

	if len(conn.Edges) != 3 {
		t.Fatalf("got %d edges, want 3", len(conn.Edges))
	}
	if conn.Edges[0].Cursor != "cur_1" || conn.Edges[0].Node.Name != "a" {
		t.Errorf("edge0 = %+v", conn.Edges[0])
	}
	if conn.PageInfo.StartCursor != "cur_1" {
		t.Errorf("StartCursor = %q, want cur_1", conn.PageInfo.StartCursor)
	}
	if conn.PageInfo.EndCursor != "cur_3" {
		t.Errorf("EndCursor = %q, want cur_3", conn.PageInfo.EndCursor)
	}
	if !conn.PageInfo.HasNextPage {
		t.Error("HasNextPage = false, want true")
	}
	if conn.PageInfo.HasPreviousPage {
		t.Error("HasPreviousPage = true, want false")
	}
}

func TestConnectEmpty(t *testing.T) {
	conn := Connect([]node{}, func(n node) string { return n.ID }, false, true)
	if len(conn.Edges) != 0 {
		t.Fatalf("got %d edges, want 0", len(conn.Edges))
	}
	if conn.PageInfo.StartCursor != "" || conn.PageInfo.EndCursor != "" {
		t.Errorf("empty page cursors should be blank, got %+v", conn.PageInfo)
	}
	if conn.PageInfo.HasNextPage {
		t.Error("HasNextPage should be false")
	}
	if !conn.PageInfo.HasPreviousPage {
		t.Error("HasPreviousPage should be true")
	}
}

func TestConnectSingle(t *testing.T) {
	conn := Connect([]node{{"7", "g"}}, func(n node) string { return n.ID }, false, false)
	if conn.PageInfo.StartCursor != "7" || conn.PageInfo.EndCursor != "7" {
		t.Errorf("single page start==end==7, got %+v", conn.PageInfo)
	}
}

func TestConnectJSONShape(t *testing.T) {
	items := []node{{"1", "a"}}
	conn := Connect(items, func(n node) string { return "c" + n.ID }, true, true)
	b, err := json.Marshal(conn)
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["edges"]; !ok {
		t.Error("missing edges in JSON")
	}
	pi, ok := raw["pageInfo"]
	if !ok {
		t.Fatal("missing pageInfo in JSON")
	}
	var info map[string]json.RawMessage
	if err := json.Unmarshal(pi, &info); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"hasNextPage", "hasPreviousPage", "startCursor", "endCursor"} {
		if _, ok := info[k]; !ok {
			t.Errorf("pageInfo missing spec field %q", k)
		}
	}
}

func TestConnectManyCursors(t *testing.T) {
	items := make([]node, 5)
	for i := range items {
		items[i] = node{ID: strconv.Itoa(i)}
	}
	conn := Connect(items, func(n node) string { return n.ID }, true, false)
	if conn.PageInfo.StartCursor != "0" || conn.PageInfo.EndCursor != "4" {
		t.Errorf("start/end = %q/%q, want 0/4", conn.PageInfo.StartCursor, conn.PageInfo.EndCursor)
	}
}
