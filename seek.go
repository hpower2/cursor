package cursor

import (
	"strconv"
	"strings"
)

// Direction is the sort order of a single key column.
type Direction int

const (
	// Asc sorts ascending (the default zero value).
	Asc Direction = iota
	// Desc sorts descending.
	Desc Direction = iota
)

func (d Direction) String() string {
	if d == Desc {
		return "DESC"
	}
	return "ASC"
}

// Dialect controls how positional placeholders are rendered in the generated SQL.
type Dialect int

const (
	// Question renders database/sql style "?" placeholders.
	Question Dialect = iota
	// Dollar renders pgx/lib-pq style "$1", "$2", ... placeholders.
	Dollar Dialect = iota
)

// Column is one component of a composite sort key: the SQL column name and the
// direction it is sorted in.
type Column struct {
	Name string
	Dir  Direction
}

// SeekKey describes an ordered, typed composite sort key used to drive keyset
// pagination. The columns are listed most-significant first, exactly as they
// appear in the ORDER BY.
//
// A SeekKey is intentionally small and dependency-free: it knows how to emit the
// WHERE seek predicate and the matching ORDER BY for a given dialect and paging
// direction, but it owns only the pagination clause — never your whole SELECT.
type SeekKey struct {
	Columns []Column
}

// NewSeekKey builds a SeekKey from the given columns (most-significant first).
func NewSeekKey(cols ...Column) SeekKey {
	return SeekKey{Columns: cols}
}

// Placeholder renders the n-th (1-based) positional placeholder for the dialect:
// "?" for Question and "$n" for Dollar. It is exported so callers assembling the
// rest of their SELECT (e.g. the LIMIT placeholder) can stay dialect-consistent.
func (d Dialect) Placeholder(n int) string {
	if d == Dollar {
		return "$" + strconv.Itoa(n)
	}
	return "?"
}

// effectiveDir flips the column direction when paging backward, because reading
// the previous page means walking the index in the opposite order.
func effectiveDir(dir Direction, backward bool) Direction {
	if !backward {
		return dir
	}
	if dir == Asc {
		return Desc
	}
	return Asc
}

// OrderBy returns the "col1 DIR, col2 DIR, ..." clause (without the leading
// "ORDER BY") for paging in the requested direction. When backward is true every
// column's direction is reversed so the database walks toward the previous page;
// callers must then re-reverse the returned rows to restore natural order.
func (k SeekKey) OrderBy(backward bool) string {
	parts := make([]string, len(k.Columns))
	for i, c := range k.Columns {
		parts[i] = c.Name + " " + effectiveDir(c.Dir, backward).String()
	}
	return strings.Join(parts, ", ")
}

// Predicate generates the row-wise seek WHERE clause that selects every row
// strictly after the cursor position, honoring each column's ASC/DESC direction
// and the paging direction.
//
// It returns the SQL fragment (without a leading "WHERE") and the ordered list of
// 1-based placeholder argument positions. The fragment is expanded into the
// classic lexicographic comparison so it works on every SQL engine, not just
// those supporting native row-value comparison:
//
//	(a > ?) OR (a = ? AND b > ?)
//
// startArg is the 1-based index of the first placeholder to emit (use 1 when the
// seek values are the only bound parameters). The returned int is the next free
// placeholder index, so callers can chain further bound values (e.g. LIMIT).
func (k SeekKey) Predicate(dialect Dialect, backward bool, startArg int) (sql string, nextArg int) {
	if len(k.Columns) == 0 {
		return "", startArg
	}

	arg := startArg
	// ph emits the next placeholder and advances the counter.
	ph := func() string {
		s := dialect.Placeholder(arg)
		arg++
		return s
	}

	// cmpOp picks the comparison operator for a column given its effective
	// direction: ascending seeks forward with ">", descending with "<".
	cmpOp := func(dir Direction) string {
		if effectiveDir(dir, backward) == Desc {
			return "<"
		}
		return ">"
	}

	var terms []string
	// Term i: all columns before i are equal, and column i is strictly past the
	// cursor. The union of these disjoint terms is the full seek predicate.
	for i := 0; i < len(k.Columns); i++ {
		var conds []string
		for j := 0; j < i; j++ {
			conds = append(conds, k.Columns[j].Name+" = "+ph())
		}
		conds = append(conds, k.Columns[i].Name+" "+cmpOp(k.Columns[i].Dir)+" "+ph())
		terms = append(terms, "("+strings.Join(conds, " AND ")+")")
	}

	return strings.Join(terms, " OR "), arg
}

// Args returns the bound parameter values in the exact order the placeholders
// produced by Predicate expect them. values must hold one entry per column, in
// the same column order as the SeekKey; they are the sort-key values of the last
// row on the current page (the cursor position).
//
// The expansion mirrors Predicate's lexicographic terms:
//
//	columns (a, b)  ->  args (a, a, b)
//	columns (a,b,c) ->  args (a, a,b, a,b,c)
func (k SeekKey) Args(values ...any) []any {
	var out []any
	for i := 0; i < len(k.Columns) && i < len(values); i++ {
		for j := 0; j <= i; j++ {
			out = append(out, values[j])
		}
	}
	return out
}
