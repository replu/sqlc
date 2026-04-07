package source

import (
	"strings"
	"testing"
)

func TestStripCommentsOptimizerHint(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantSQL      string
		wantHintKept bool
	}{
		{
			name:         "standalone optimizer hint line is preserved",
			input:        "-- name: GetUser :one\n/*+ MAX_EXECUTION_TIME(1000) */\nSELECT id FROM t1 WHERE id = ?",
			wantSQL:      "/*+ MAX_EXECUTION_TIME(1000) */\nSELECT id FROM t1 WHERE id = ?",
			wantHintKept: true,
		},
		{
			name:         "inline optimizer hint is preserved",
			input:        "-- name: GetUser :one\nSELECT /*+ MAX_EXECUTION_TIME(1000) */ id FROM t1 WHERE id = ?",
			wantSQL:      "SELECT /*+ MAX_EXECUTION_TIME(1000) */ id FROM t1 WHERE id = ?",
			wantHintKept: true,
		},
		{
			name:         "regular block comment is still stripped",
			input:        "-- name: GetUser :one\n/* regular comment */\nSELECT id FROM t1 WHERE id = ?",
			wantSQL:      "SELECT id FROM t1 WHERE id = ?",
			wantHintKept: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := StripComments(tc.input)
			if err != nil {
				t.Fatalf("StripComments error: %v", err)
			}
			hasHint := strings.Contains(got, "/*+")
			if hasHint != tc.wantHintKept {
				t.Errorf("hint preserved=%v, want %v; sql=%q", hasHint, tc.wantHintKept, got)
			}
			if got != tc.wantSQL {
				t.Errorf("sql mismatch\ngot:  %q\nwant: %q", got, tc.wantSQL)
			}
		})
	}
}
