package cursor

import (
	"net/http/httptest"
	"testing"
)

func TestParseParams(t *testing.T) {
	cfg := LimitConfig{Default: 25, Max: 100}

	tests := []struct {
		name       string
		url        string
		wantCursor string
		wantLimit  int
	}{
		{"both present", "/items?cursor=abc&limit=50", "abc", 50},
		{"missing both", "/items", "", 25},
		{"missing limit uses default", "/items?cursor=xyz", "xyz", 25},
		{"missing cursor", "/items?limit=10", "", 10},
		{"over cap clamped", "/items?limit=1000", "", 100},
		{"exactly cap", "/items?limit=100", "", 100},
		{"zero falls to default", "/items?limit=0", "", 25},
		{"negative falls to default", "/items?limit=-5", "", 25},
		{"non-numeric falls to default", "/items?limit=abc", "", 25},
		{"empty limit falls to default", "/items?limit=", "", 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			got := ParseParams(req, cfg)
			if got.Cursor != tt.wantCursor {
				t.Errorf("Cursor = %q, want %q", got.Cursor, tt.wantCursor)
			}
			if got.Limit != tt.wantLimit {
				t.Errorf("Limit = %d, want %d", got.Limit, tt.wantLimit)
			}
		})
	}
}

func TestParseParamsZeroConfigDefaults(t *testing.T) {
	// Zero-value config must still be safe: default 20, max 100.
	req := httptest.NewRequest("GET", "/items", nil)
	if got := ParseParams(req, LimitConfig{}); got.Limit != 20 {
		t.Errorf("zero-config default Limit = %d, want 20", got.Limit)
	}

	req = httptest.NewRequest("GET", "/items?limit=99999", nil)
	if got := ParseParams(req, LimitConfig{}); got.Limit != 100 {
		t.Errorf("zero-config max Limit = %d, want 100", got.Limit)
	}
}

func TestParseParamsCustomParamNames(t *testing.T) {
	cfg := LimitConfig{Default: 10, Max: 50, Param: "page_size", CursorParam: "page_token"}
	req := httptest.NewRequest("GET", "/items?page_token=tok&page_size=5", nil)
	got := ParseParams(req, cfg)
	if got.Cursor != "tok" {
		t.Errorf("Cursor = %q, want %q", got.Cursor, "tok")
	}
	if got.Limit != 5 {
		t.Errorf("Limit = %d, want 5", got.Limit)
	}
}

func TestParseParamsDefaultClampedToMax(t *testing.T) {
	// If Default exceeds Max, the effective default must not exceed Max.
	cfg := LimitConfig{Default: 500, Max: 30}
	req := httptest.NewRequest("GET", "/items", nil)
	if got := ParseParams(req, cfg); got.Limit != 30 {
		t.Errorf("Limit = %d, want 30 (default clamped to max)", got.Limit)
	}
}
