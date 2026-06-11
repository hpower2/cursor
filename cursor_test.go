package cursor

import "testing"

type key struct {
	CreatedAt int64  `json:"c"`
	ID        string `json:"id"`
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	in := key{CreatedAt: 1718200000, ID: "u_42"}
	tok, err := Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}
	var out key
	if err := Decode(tok, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("round trip mismatch: %+v vs %+v", out, in)
	}
}

func TestDecodeInvalid(t *testing.T) {
	var out key
	if err := Decode("!!!not-base64!!!", &out); err != ErrInvalidCursor {
		t.Fatalf("want ErrInvalidCursor, got %v", err)
	}
}

func TestSliceHasMore(t *testing.T) {
	limit := 3
	batch := []key{{1, "a"}, {2, "b"}, {3, "c"}, {4, "d"}} // limit+1 fetched
	page, err := Slice(batch, limit, func(k key) (any, error) { return k, nil })
	if err != nil {
		t.Fatal(err)
	}
	if !page.HasMore {
		t.Fatal("expected HasMore=true")
	}
	if len(page.Items) != 3 {
		t.Fatalf("got %d items, want 3", len(page.Items))
	}
	if page.Next == "" {
		t.Fatal("expected a Next cursor")
	}
	// Next cursor must point at the last *returned* item (c), not the sentinel (d).
	var k key
	if err := Decode(page.Next, &k); err != nil {
		t.Fatal(err)
	}
	if k.ID != "c" {
		t.Fatalf("next cursor at %q, want last returned item %q", k.ID, "c")
	}
}

func TestSliceLastPage(t *testing.T) {
	limit := 5
	batch := []key{{1, "a"}, {2, "b"}}
	page, err := Slice(batch, limit, func(k key) (any, error) { return k, nil })
	if err != nil {
		t.Fatal(err)
	}
	if page.HasMore {
		t.Fatal("expected HasMore=false")
	}
	if page.Next != "" {
		t.Fatal("expected empty Next on last page")
	}
	if len(page.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(page.Items))
	}
}
