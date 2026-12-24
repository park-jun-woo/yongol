//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what takeNameCandidate — 첫 name 주석을 영역 첫머리·줄 첫머리에서만 받아 읽고, 두 번째·들여 쓴·꼴 틀린 것은 진단하는지
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestTakeNameCandidate(t *testing.T) {
	cases := []struct {
		name        string
		sql         string
		i           int
		regionStart int
		h           nameHeader
		want        nameHeader
		wantDiags   []string
	}{
		{"second", "-- name: A :one\n-- name: B :one\nSELECT 1;", 1, 0,
			nameHeader{seen: true, found: true, ok: true, name: "A", cmd: schema.CmdOne},
			nameHeader{seen: true, found: true, ok: true, name: "A", cmd: schema.CmdOne},
			[]string{"2:1 MOP-004 second name comment for one statement: sqlc reads only the first one; give each query its own statement"}},
		{"indented", "SELECT 1;\n-- d\n  -- name: B :one\nSELECT 2;", 4, 9,
			nameHeader{seen: true}, nameHeader{seen: true},
			[]string{"3:3 MOP-004 sqlc reads a name comment only at the very start of a line; this one is ignored"}},
		{"right after the semicolon", "SELECT 1;-- name: B :exec\nSELECT 2;", 3, 9,
			nameHeader{seen: true}, nameHeader{seen: true, found: true, ok: true, name: "B", cmd: schema.CmdExec, offset: 9},
			[]string{}},
		{"line start, malformed", "SELECT 1;\n-- name: B\nSELECT 2;", 3, 9,
			nameHeader{seen: true}, nameHeader{seen: true, found: true, offset: 10},
			[]string{`2:1 MOP-004 name comment "-- name: B" has no query kind (:one, :many, :exec, ...)`}},
		{"file start", "-- name: A :many\nSELECT 1;", 0, 0,
			nameHeader{seen: true}, nameHeader{seen: true, found: true, ok: true, name: "A", cmd: schema.CmdMany},
			[]string{}},
	}
	for _, tc := range cases {
		qf := &queryFile{sourceFile: testFile(t, tc.sql), embeds: map[int]bool{}, headers: map[int]bool{}}
		h := tc.h
		takeNameCandidate(qf, &h, tc.i, tc.regionStart)
		if h != tc.want {
			t.Errorf("%s: header = %+v, want %+v", tc.name, h, tc.want)
		}
		if d := diagLines(qf.diags); !slices.Equal(d, tc.wantDiags) {
			t.Errorf("%s: diags %q, want %q", tc.name, d, tc.wantDiags)
		}
	}
}
