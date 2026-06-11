package cursor

import (
	"net/http"
	"strconv"
)

// LimitConfig configures how the limit query parameter is parsed and clamped.
type LimitConfig struct {
	// Default is used when the limit parameter is absent or empty.
	Default int
	// Max is the inclusive upper bound; a requested limit above it is clamped down.
	Max int
	// Param is the query-parameter name for the limit (defaults to "limit").
	Param string
	// CursorParam is the query-parameter name for the cursor (defaults to "cursor").
	CursorParam string
}

func (c LimitConfig) limitParam() string {
	if c.Param != "" {
		return c.Param
	}
	return "limit"
}

func (c LimitConfig) cursorParam() string {
	if c.CursorParam != "" {
		return c.CursorParam
	}
	return "cursor"
}

// PageParams holds the parsed, validated pagination inputs from a request.
type PageParams struct {
	// Cursor is the raw cursor token from the query string ("" when absent).
	Cursor string
	// Limit is the clamped page size, guaranteed to be in [1, Max].
	Limit int
}

// ParseParams reads the cursor and limit query parameters from r and returns them
// clamped according to cfg.
//
// Clamping rules for the limit:
//   - missing, empty, non-numeric, or <= 0  -> cfg.Default
//   - greater than cfg.Max                  -> cfg.Max
//   - otherwise                             -> the requested value
//
// If cfg.Default is non-positive it falls back to 20, and if cfg.Max is
// non-positive it falls back to 100, so a zero-value LimitConfig is still safe.
func ParseParams(r *http.Request, cfg LimitConfig) PageParams {
	def := cfg.Default
	if def <= 0 {
		def = 20
	}
	max := cfg.Max
	if max <= 0 {
		max = 100
	}
	if def > max {
		def = max
	}

	q := r.URL.Query()
	limit := def
	if raw := q.Get(cfg.limitParam()); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > max {
		limit = max
	}

	return PageParams{
		Cursor: q.Get(cfg.cursorParam()),
		Limit:  limit,
	}
}
