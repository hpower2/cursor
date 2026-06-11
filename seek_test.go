package cursor

import (
	"reflect"
	"testing"
)

func TestSeekPredicateGolden(t *testing.T) {
	tests := []struct {
		name     string
		key      SeekKey
		dialect  Dialect
		backward bool
		startArg int
		wantSQL  string
		wantNext int
	}{
		{
			name:     "two col asc/asc forward question",
			key:      NewSeekKey(Column{"created_at", Asc}, Column{"id", Asc}),
			dialect:  Question,
			backward: false,
			startArg: 1,
			wantSQL:  "(created_at > ?) OR (created_at = ? AND id > ?)",
			wantNext: 4,
		},
		{
			name:     "two col asc/asc forward dollar",
			key:      NewSeekKey(Column{"created_at", Asc}, Column{"id", Asc}),
			dialect:  Dollar,
			backward: false,
			startArg: 1,
			wantSQL:  "(created_at > $1) OR (created_at = $2 AND id > $3)",
			wantNext: 4,
		},
		{
			name:     "two col desc/asc forward dollar",
			key:      NewSeekKey(Column{"created_at", Desc}, Column{"id", Asc}),
			dialect:  Dollar,
			backward: false,
			startArg: 1,
			wantSQL:  "(created_at < $1) OR (created_at = $2 AND id > $3)",
			wantNext: 4,
		},
		{
			name:     "two col asc/asc backward dollar flips ops",
			key:      NewSeekKey(Column{"created_at", Asc}, Column{"id", Asc}),
			dialect:  Dollar,
			backward: true,
			startArg: 1,
			wantSQL:  "(created_at < $1) OR (created_at = $2 AND id < $3)",
			wantNext: 4,
		},
		{
			name:     "two col desc/desc backward question flips to gt",
			key:      NewSeekKey(Column{"created_at", Desc}, Column{"id", Desc}),
			dialect:  Question,
			backward: true,
			startArg: 1,
			wantSQL:  "(created_at > ?) OR (created_at = ? AND id > ?)",
			wantNext: 4,
		},
		{
			name:     "single col asc forward question",
			key:      NewSeekKey(Column{"id", Asc}),
			dialect:  Question,
			backward: false,
			startArg: 1,
			wantSQL:  "(id > ?)",
			wantNext: 2,
		},
		{
			name:     "dollar with nonzero start arg",
			key:      NewSeekKey(Column{"created_at", Asc}, Column{"id", Asc}),
			dialect:  Dollar,
			backward: false,
			startArg: 5,
			wantSQL:  "(created_at > $5) OR (created_at = $6 AND id > $7)",
			wantNext: 8,
		},
		{
			name:     "three col asc/desc/asc forward dollar",
			key:      NewSeekKey(Column{"a", Asc}, Column{"b", Desc}, Column{"c", Asc}),
			dialect:  Dollar,
			backward: false,
			startArg: 1,
			wantSQL:  "(a > $1) OR (a = $2 AND b < $3) OR (a = $4 AND b = $5 AND c > $6)",
			wantNext: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSQL, gotNext := tt.key.Predicate(tt.dialect, tt.backward, tt.startArg)
			if gotSQL != tt.wantSQL {
				t.Errorf("SQL mismatch\n got: %s\nwant: %s", gotSQL, tt.wantSQL)
			}
			if gotNext != tt.wantNext {
				t.Errorf("nextArg = %d, want %d", gotNext, tt.wantNext)
			}
		})
	}
}

func TestSeekOrderByGolden(t *testing.T) {
	k := NewSeekKey(Column{"created_at", Desc}, Column{"id", Asc})

	if got, want := k.OrderBy(false), "created_at DESC, id ASC"; got != want {
		t.Errorf("forward OrderBy = %q, want %q", got, want)
	}
	if got, want := k.OrderBy(true), "created_at ASC, id DESC"; got != want {
		t.Errorf("backward OrderBy = %q, want %q", got, want)
	}
}

func TestSeekArgsExpansion(t *testing.T) {
	k := NewSeekKey(Column{"created_at", Asc}, Column{"id", Asc})
	got := k.Args(int64(100), "u_7")
	want := []any{int64(100), int64(100), "u_7"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Args = %v, want %v", got, want)
	}

	k3 := NewSeekKey(Column{"a", Asc}, Column{"b", Asc}, Column{"c", Asc})
	got3 := k3.Args(1, 2, 3)
	want3 := []any{1, 1, 2, 1, 2, 3}
	if !reflect.DeepEqual(got3, want3) {
		t.Errorf("Args3 = %v, want %v", got3, want3)
	}
}

func TestSeekEmptyKey(t *testing.T) {
	var k SeekKey
	sql, next := k.Predicate(Question, false, 1)
	if sql != "" || next != 1 {
		t.Errorf("empty key: got (%q, %d), want (%q, 1)", sql, next, "")
	}
}
