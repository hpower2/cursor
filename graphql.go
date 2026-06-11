package cursor

// PageInfo is the Relay-style connection metadata describing where a page sits
// within the full result set. Field names and JSON tags follow the GraphQL Cursor
// Connections specification so the struct serializes directly into a `pageInfo`.
type PageInfo struct {
	HasNextPage     bool   `json:"hasNextPage"`
	HasPreviousPage bool   `json:"hasPreviousPage"`
	StartCursor     string `json:"startCursor"`
	EndCursor       string `json:"endCursor"`
}

// Edge wraps a node with its cursor, as required by a Relay connection's `edges`.
type Edge[T any] struct {
	Cursor string `json:"cursor"`
	Node   T      `json:"node"`
}

// Connection is a Relay-style connection: a list of edges plus page metadata.
type Connection[T any] struct {
	Edges    []Edge[T] `json:"edges"`
	PageInfo PageInfo  `json:"pageInfo"`
}

// Connect builds a Relay Connection from a slice of items, a per-item cursor
// function, and flags describing neighbouring pages.
//
//   - cursorOf returns the opaque cursor for an item (e.g. the result of
//     SignedCodec.Encode or cursor.Encode over the item's sort key).
//   - hasNext / hasPrev describe whether pages exist after / before this one;
//     callers typically derive hasNext from a fetched limit+1 sentinel and
//     hasPrev from whether an incoming cursor was supplied.
//
// startCursor and endCursor are taken from the first and last edges; for an empty
// page both are "" and both hasNextPage/hasPreviousPage are reported as given.
func Connect[T any](items []T, cursorOf func(T) string, hasNext, hasPrev bool) Connection[T] {
	edges := make([]Edge[T], len(items))
	for i, it := range items {
		edges[i] = Edge[T]{Cursor: cursorOf(it), Node: it}
	}

	info := PageInfo{
		HasNextPage:     hasNext,
		HasPreviousPage: hasPrev,
	}
	if len(edges) > 0 {
		info.StartCursor = edges[0].Cursor
		info.EndCursor = edges[len(edges)-1].Cursor
	}

	return Connection[T]{Edges: edges, PageInfo: info}
}
